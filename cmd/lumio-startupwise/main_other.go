//go:build !windows

package main

import (
	"fmt"

	"github.com/lumiocraft/lumio-startupwise/internal/startup"
)

func platformMain(startup.Options) int {
	fmt.Println("lumio-startupwise reads the Windows startup list. Use --demo to see a made-up list.")
	return 2
}
