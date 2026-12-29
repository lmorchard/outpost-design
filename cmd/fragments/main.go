// Command fragments regenerates the shared HTML fragments that non-Go
// outposts vendor into their build pipelines. The single source of truth is
// AllOutposts() in the parent package; running `go generate ./...` (or
// `go run ./cmd/fragments`) re-emits every site's nav and branding fragment
// so a change to the network list propagates everywhere at once.
//
// Output lands in fragments/<slug>/ as:
//   nav.html       the Outposts dropdown (current site marked active)
//   branding.html  the mini-masthead lockup
//   favicon.html   the canonical favicon link tags
package main

import (
	"fmt"
	"os"
	"path/filepath"

	design "github.com/lmorchard/outpost-design"
)

func main() {
	out := "fragments"
	for _, o := range design.AllOutposts() {
		dir := filepath.Join(out, o.Slug)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		files := map[string]string{
			"nav.html":      design.OutpostNavHTML(o.Slug),
			"branding.html": design.SiteBrandingHTML(o.Slug, o.Title, o.URL),
			"favicon.html":  design.FaviconHTMLStr(),
		}
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		fmt.Printf("fragments/%s/ (nav, branding, favicon)\n", o.Slug)
	}
}