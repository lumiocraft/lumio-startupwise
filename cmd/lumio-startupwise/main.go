// Command lumio-startupwise shows what starts with Windows and turns entries off
// and on again without deleting anything.
package main

import (
	"fmt"
	"os"

	"github.com/lumiocraft/lumio-startupwise/internal/startup"
)

var version = "dev"

func main() {
	o, err := startup.ParseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "lumio-startupwise:", err)
		fmt.Fprint(os.Stderr, startup.Usage)
		os.Exit(2)
	}
	switch {
	case o.Help:
		fmt.Print(startup.Usage)
	case o.Version:
		fmt.Println("lumio-startupwise", version)
	case o.Demo:
		fmt.Print(startup.Demo())
	default:
		os.Exit(platformMain(o))
	}
}

func writeFile(n string, b []byte) error { return os.WriteFile(n, b, 0o644) }
