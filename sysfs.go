package main

// Pure helpers for the Linux scanner, kept free of OS calls so they are tested on any platform.

import (
	"regexp"
	"strconv"
	"strings"
)

// gtGen turns a sysfs link speed ("8.0 GT/s PCIe", "16 GT/s") into a PCIe generation.
func gtGen(s string) int {
	f, err := strconv.ParseFloat(strings.Fields(s + " x")[0], 64)
	if err != nil {
		return 0
	}
	for gen, gt := range []float64{2.5, 5, 8, 16, 32, 64} {
		if f == gt {
			return gen + 1
		}
	}
	return 0
}

// keyValue reads "key: value" (cpuinfo) or key="value" (os-release) text and returns the first match.
func keyValue(text, key, sep string) string {
	for _, line := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(line, sep)
		if ok && strings.TrimSpace(k) == key {
			return clean(strings.Trim(strings.TrimSpace(v), `"`))
		}
	}
	return ""
}

// busFromPath guesses the bus of a block device from its resolved sysfs path.
func busFromPath(name, path string) string {
	switch {
	case strings.HasPrefix(name, "nvme"):
		return "nvme"
	case strings.Contains(path, "/usb"):
		return "usb"
	case strings.HasPrefix(name, "mmcblk"):
		return "mmc"
	case strings.Contains(path, "/ata"):
		return "sata"
	case strings.Contains(path, "/MSFT1000") || strings.Contains(path, "/virtio") || strings.HasPrefix(name, "vd") || strings.HasPrefix(name, "xvd"):
		return "" // virtual disk: skipped
	}
	return "other"
}

// Hidden NVMe multipath paths (nvme0c0n1) and eMMC boot/RPMB areas (mmcblk0boot0) are parts
// of a drive already listed, not drives of their own.
var partOfDrive = regexp.MustCompile(`^(nvme\d+c\d+n\d+|mmcblk\d+(boot\d+|rpmb))$`)

// skipBlock is true for block devices that are never real drives.
func skipBlock(name string) bool {
	if partOfDrive.MatchString(name) {
		return true
	}
	for _, p := range []string{"loop", "ram", "zram", "dm-", "md", "sr", "nbd", "fd"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}
