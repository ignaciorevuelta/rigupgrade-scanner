//go:build linux

package main

// Linux scanner: same payload as Windows, read from sysfs. The full SMBIOS table needs root
// (sudo); without it only the make and model are read and the report says memory is unknown.

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

var baseURL = "https://rigupgrade.com"

func main() {
	raw, err := os.ReadFile("/sys/firmware/dmi/tables/DMI")
	sm := parseSMBIOS(raw)
	if err != nil { // not root: the readable DMI names are still enough to find the spec sheet
		id := func(f string) string { b, _ := os.ReadFile("/sys/class/dmi/id/" + f); return clean(string(b)) }
		sm.System = System{Mfr: id("sys_vendor"), Model: id("product_name"), Version: id("product_version"), Family: id("product_family")}
		sm.Board = Board{Mfr: id("board_vendor"), Model: id("board_name")}
	}
	p := Payload{V: 1, SMBIOS: sm, CPU: cpuName(), OS: osName(), Disks: readDisks()}

	if len(os.Args) > 1 && os.Args[1] == "-json" {
		b, _ := json.MarshalIndent(p, "", "  ")
		os.Stdout.Write(append(b, '\n'))
		return
	}

	es := strings.HasPrefix(os.Getenv("LANG"), "es") || strings.HasPrefix(os.Getenv("LANGUAGE"), "es")
	msg := func(en, sp string) string {
		if es {
			return sp
		}
		return en
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, msg("Memory details need root: run it with sudo for a full report.",
			"Los datos de memoria necesitan root: ejecútalo con sudo para un informe completo."))
	}
	data, err := encode(p)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	url := baseURL + msg("/en/r#", "/es/r#") + data
	fmt.Println(msg("Your report (open this link in your browser):", "Tu informe (abre este enlace en el navegador):"))
	fmt.Println(url)
	// A browser started as root misbehaves, so under sudo we only print the link.
	if os.Geteuid() != 0 {
		exec.Command("xdg-open", url).Start()
	}
}

func cpuName() string {
	b, _ := os.ReadFile("/proc/cpuinfo")
	return keyValue(string(b), "model name", ":")
}

func osName() string {
	b, _ := os.ReadFile("/etc/os-release")
	if n := keyValue(string(b), "PRETTY_NAME", "="); n != "" {
		return n
	}
	return "Linux"
}

func readFile(path string) string { b, _ := os.ReadFile(path); return strings.TrimSpace(string(b)) }

func readDisks() []Disk {
	disks := []Disk{}
	entries, _ := os.ReadDir("/sys/block")
	for _, e := range entries {
		name := e.Name()
		if skipBlock(name) {
			continue
		}
		dir := "/sys/block/" + name
		real, _ := filepath.EvalSymlinks(dir)
		bus := busFromPath(name, real)
		if bus == "" {
			continue
		}
		// Vendor + model only; serial numbers are never read.
		vendor := readFile(dir + "/device/vendor")
		if vendor == "ATA" { // libata's placeholder, not a maker
			vendor = ""
		}
		d := Disk{Bus: bus, Model: clean(strings.TrimSpace(vendor + " " + readFile(dir+"/device/model")))}
		if rot := readFile(dir + "/queue/rotational"); rot != "" {
			ssd := rot == "0"
			d.SSD = &ssd
		}
		if n, err := strconv.ParseInt(readFile(dir+"/size"), 10, 64); err == nil {
			d.SizeGB = int(n * 512 / 1e9)
		}
		d.Removable = readFile(dir+"/removable") == "1"
		if bus == "nvme" {
			// dir/device is the NVMe controller; its "device" is the PCI function, whose parent is the port.
			pci, err := filepath.EvalSymlinks(dir + "/device/device")
			if err != nil { // multipath: dir/device is the subsystem; take its first controller
				if m, _ := filepath.Glob(dir + "/device/nvme*/device"); len(m) > 0 {
					pci, _ = filepath.EvalSymlinks(m[0])
				}
			}
			if l := gtGen(readFile(pci + "/current_link_speed")); l > 0 {
				d.PCIe = &PCIe{Link: l, Dev: gtGen(readFile(pci + "/max_link_speed")), Slot: gtGen(readFile(filepath.Dir(pci) + "/max_link_speed"))}
			}
		}
		disks = append(disks, d)
	}
	return disks
}
