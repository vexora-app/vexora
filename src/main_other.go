//go:build !windows || fake

package main

import (
	"fmt"
	"os"
)

// Development entry point: serves the interface against the simulated machine.
func main() {
	root := os.Getenv("WT_ROOT")
	if root == "" {
		root, _ = os.MkdirTemp("", "wintuner-fake")
	}
	app := NewApp(newFakeSys(root, os.Getenv("WT_NOADMIN") == ""))
	if p := os.Getenv("WT_TOKEN"); p != "" {
		app.token = p
	}
	go app.Discover()
	url, err := app.Serve()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(url)
	select {}
}
