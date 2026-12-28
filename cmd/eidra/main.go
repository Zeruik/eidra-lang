package main

import (
	"os"

	"github.com/Zeruik/eidra-lang/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
