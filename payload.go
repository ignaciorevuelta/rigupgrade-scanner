package main

import (
	"encoding/base64"
	"encoding/json"
)

// PCIe generations of an NVMe drive. Only small integers leave the program.
type PCIe struct {
	Link int `json:"link_gen,omitempty"` // generation the drive is running at now
	Dev  int `json:"dev_gen,omitempty"`  // highest generation the drive supports
	Slot int `json:"slot_gen,omitempty"` // highest generation of the port (slot) above it
}

type Disk struct {
	Model     string `json:"model,omitempty"`
	Bus       string `json:"bus"`     // sata, nvme, usb, ata, atapi, scsi, sas, raid, sd, mmc, other
	SSD       *bool  `json:"ssd"`     // nil = unknown
	SizeGB    int    `json:"size_gb"` // decimal GB, 0 = unknown
	Removable bool   `json:"removable,omitempty"`
	PCIe      *PCIe  `json:"pcie,omitempty"` // NVMe only; nil = unknown
}

// Payload is everything that leaves the program. Keep it a whitelist.
type Payload struct {
	V int `json:"v"`
	SMBIOS
	CPU   string `json:"cpu,omitempty"`
	OS    string `json:"os,omitempty"`
	Disks []Disk `json:"disks"`
}

func encode(p Payload) (string, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
