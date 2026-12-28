// Command shadcn-mygo adds shadcn-mygo components to a Go project under pkg/.
package main

import (
	"os"

	"github.com/mingslife/shadcn-mygo/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
