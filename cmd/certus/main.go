// Command certus is a study tool for rigorous numerics.
package main

import (
	"os"

	"Certus/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
