// Command schemacheck meta-validates the JSON Schemas of the contracts
// directory (events and WebSocket frames). CI runs it through
// `pnpm --filter @findme/contracts validate:schemas`.
//
// Usage: schemacheck <contracts-dir>
package main

import (
	"fmt"
	"os"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: schemacheck <contracts-dir>")
		os.Exit(2)
	}
	checked, err := eventschema.CheckSchemas(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, path := range checked {
		fmt.Println("ok", path)
	}
	fmt.Printf("%d schemas valid\n", len(checked))
}
