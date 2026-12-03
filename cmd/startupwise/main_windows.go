//go:build windows

package main

import (
	"fmt"
	"os"

	"github.com/lumiocraft/startupwise/internal/startup"
	"github.com/lumiocraft/startupwise/internal/winstart"
)

func platformMain(o startup.Options) int {
	if o.Self {
		return winstart.Selftest()
	}
	out, code := startup.Run(o, winstart.Backend{}, writeFile, os.ReadFile)
	fmt.Print(out)
	return code
}
