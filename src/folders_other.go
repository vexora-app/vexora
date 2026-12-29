//go:build !windows

package main

import "io/fs"

func onlineOnly(fs.FileInfo) bool { return false }
