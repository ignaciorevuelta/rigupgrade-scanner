package main

import "testing"

func TestGtGen(t *testing.T) {
	for in, want := range map[string]int{"2.5 GT/s PCIe": 1, "8.0 GT/s PCIe": 3, "16 GT/s": 4, "32.0 GT/s PCIe": 5, "Unknown": 0, "": 0} {
		if got := gtGen(in); got != want {
			t.Errorf("gtGen(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestKeyValue(t *testing.T) {
	if got := keyValue("processor\t: 0\nmodel name\t: Intel(R) Core(TM) i5-1135G7 @ 2.40GHz\n", "model name", ":"); got == "" {
		t.Error("cpuinfo model name not found")
	}
	if got := keyValue("NAME=\"Ubuntu\"\nPRETTY_NAME=\"Ubuntu 24.04.1 LTS\"\n", "PRETTY_NAME", "="); got != "Ubuntu 24.04.1 LTS" {
		t.Errorf("os-release: %q", got)
	}
}

func TestBusFromPath(t *testing.T) {
	cases := [][3]string{
		{"nvme0n1", "/devices/pci0000:00/0000:00:1d.0/0000:02:00.0/nvme/nvme0/nvme0n1", "nvme"},
		{"sda", "/devices/pci0000:00/0000:00:17.0/ata1/host0/target0:0:0/0:0:0:0/block/sda", "sata"},
		{"sdb", "/devices/pci0000:00/0000:00:14.0/usb2/2-1/2-1:1.0/host2/block/sdb", "usb"},
		{"vda", "/devices/pci0000:00/0000:00:04.0/virtio1/block/vda", ""},
		{"sda", "/devices/LNXSYSTM:00/LNXSYBUS:00/ACPI0004:00/MSFT1000:00/fd1d2cbd/host0/target0:0:0/0:0:0:0/block/sda", ""},
	}
	for _, c := range cases {
		if got := busFromPath(c[0], c[1]); got != c[2] {
			t.Errorf("busFromPath(%s) = %q, want %q", c[0], got, c[2])
		}
	}
	if !skipBlock("loop3") || !skipBlock("nvme0c0n1") || !skipBlock("mmcblk0boot0") || !skipBlock("mmcblk0rpmb") ||
		skipBlock("sda") || skipBlock("nvme0n1") || skipBlock("mmcblk0") {
		t.Error("skipBlock")
	}
}
