#!/bin/sh
# Cross-compiles Vexora.exe from any OS with Go 1.24+. On Windows run the same commands in PowerShell.
# Icon + manifest + VERSIONINFO: rsrc_windows_amd64.syso, regenerated on Windows by build-resources.ps1 -Apply after a Version change in sys.go
set -e
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o dist/Vexora.exe .
printf '@echo off\r\nstart "" /wait "%%~dp0Vexora.exe" --selftest\r\n' > dist/selftest.cmd
