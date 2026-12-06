// Command gen writes internal/design/tokens.css and shadcn.css from
// tokens.json. It runs through go generate ./internal/design, from the
// package's directory.
package main

import (
	"log"
	"os"

	"github.com/nicholasjackson/tcgreplay/internal/design"
)

func main() {
	for _, f := range []struct {
		name string
		gen  func() ([]byte, error)
	}{
		{"tokens.css", design.Generate},
		{"shadcn.css", design.GenerateShadcn},
	} {
		css, err := f.gen()
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(f.name, css, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
