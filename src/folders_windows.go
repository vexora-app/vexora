package main

import (
	"io/fs"
	"syscall"
)

// onlineOnly reports a cloud placeholder (OneDrive and similar) that takes no space on the drive.
func onlineOnly(fi fs.FileInfo) bool {
	d, ok := fi.Sys().(*syscall.Win32FileAttributeData)
	return ok && d.FileAttributes&(0x00400000|0x00001000) != 0 // RECALL_ON_DATA_ACCESS, OFFLINE
}
