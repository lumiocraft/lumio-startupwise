//go:build !windows

package main

import (
	"fmt"

	"github.com/lumiocraft/startupwise/internal/startup"
)

func platformMain(startup.Options) int {
	fmt.Println("startupwise reads the Windows startup list. Use --demo to see a made-up list.")
	return 2
}
