package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// The paths travel as base64 JSON, so a file name can never become PowerShell code.
const iconScript = `$ErrorActionPreference='SilentlyContinue'
Add-Type -AssemblyName System.Drawing
$p=[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('__P__'))|ConvertFrom-Json
foreach($f in $p){
 $o=''
 if($f -and (Test-Path -LiteralPath $f -PathType Leaf)){
  $i=[System.Drawing.Icon]::ExtractAssociatedIcon($f)
  if($i){$m=New-Object IO.MemoryStream;$b=$i.ToBitmap();$b.Save($m,[System.Drawing.Imaging.ImageFormat]::Png);$o=[Convert]::ToBase64String($m.ToArray());$b.Dispose();$i.Dispose()}
 }
 'i:'+$o
}`

func extractIcons(powershell string, paths []string) []string {
	out := make([]string, len(paths))
	j, err := json.Marshal(paths)
	if err != nil || len(paths) == 0 {
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	script := strings.Replace(iconScript, "__P__", base64.StdEncoding.EncodeToString(j), 1)
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	b, err := cmd.Output()
	if err != nil {
		return out
	}
	i := 0
	for _, line := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "i:"); ok && i < len(out) {
			if v != "" {
				out[i] = "data:image/png;base64," + v
			}
			i++
		}
	}
	return out
}
