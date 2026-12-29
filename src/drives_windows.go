//go:build windows && !fake

package main

import (
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

// Drives lists internal drives only: removable and network ones are not scanned.
func (winSys) Drives() []Drive {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil
	}
	system := strings.ToUpper(os.Getenv("SystemDrive"))
	var out []Drive
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		letter := string(rune('A'+i)) + ":"
		root, _ := windows.UTF16PtrFromString(letter + `\`)
		if windows.GetDriveType(root) != windows.DRIVE_FIXED || !onDisk(letter) {
			continue
		}
		var avail, total, free uint64
		if windows.GetDiskFreeSpaceEx(root, &avail, &total, &free) != nil || total == 0 {
			continue
		}
		label := make([]uint16, 261)
		_ = windows.GetVolumeInformation(root, &label[0], uint32(len(label)), nil, nil, nil, nil, 0)
		out = append(out, Drive{Letter: letter, Label: windows.UTF16ToString(label), Size: int64(total), Free: int64(free),
			System: letter == system, root: letter + `\`})
	}
	return out
}

// onDisk leaves out virtual drives (Google Drive and the like) that call themselves fixed.
func onDisk(letter string) bool {
	name, _ := windows.UTF16PtrFromString(letter)
	buf := make([]uint16, 512)
	if _, err := windows.QueryDosDevice(name, &buf[0], uint32(len(buf))); err != nil {
		return false
	}
	return strings.HasPrefix(windows.UTF16ToString(buf), `\Device\HarddiskVolume`)
}

func (w winSys) Icons(paths []string) []string { return extractIcons(sysTool("powershell"), paths) }
