// Package design provides the unified design language assets for lmorchard.com outposts.
//
// All six outpost sites share this design foundation to prevent visual drift,
// while allowing per-site palette and layout customization.
//
// The stylesheet and maze generator are embedded at compile time and intended to be
// inlined directly into HTML templates. This eliminates render-blocking network
// roundtrips and avoids cross-origin CSS restrictions in browser theme selectors.
package design

import (
	_ "embed"
	"fmt"
	"html/template"
	"strings"
)

//go:embed outpost.css
var outpostCSS string

//go:embed maze.js
var mazeJS string

// Outpost represents an individual station in the lmorchard.com network.
type Outpost struct {
	Slug        string
	Title       string
	Description string
	URL         string
	Icon        string
	HueVar      string
}

// AllOutposts returns the canonical list of sites across the outpost network.
func AllOutposts() []Outpost {
	return []Outpost{
		{
			Slug:        "apex",
			Title:       "lmorchard.com",
			Description: "Apex & Vitality",
			URL:         "https://lmorchard.com/",
			Icon:        "🧾",
			HueVar:      "var(--hue-purple)",
		},
		{
			Slug:        "blog",
			Title:       "Blog",
			Description: "Essays & Weeknotes",
			URL:         "https://blog.lmorchard.com/",
			Icon:        "📝",
			HueVar:      "var(--hue-orange)",
		},
		{
			Slug:        "links",
			Title:       "Links",
			Description: "Bookmarks & Archive",
			URL:         "https://links.lmorchard.com/",
			Icon:        "🗃️",
			HueVar:      "var(--hue-cyan)",
		},
		{
			Slug:        "tools",
			Title:       "Tools",
			Description: "Utilities & Toys",
			URL:         "https://tools.lmorchard.com/",
			Icon:        "🧰",
			HueVar:      "var(--hue-crimson)",
		},
		{
			Slug:        "wishlist",
			Title:       "Wishlist",
			Description: "Parts & Books",
			URL:         "https://wishlist.lmorchard.com/",
			Icon:        "🎁",
			HueVar:      "var(--hue-yellow)",
		},
		{
			Slug:        "mixtapes",
			Title:       "Mixtapes",
			Description: "Playlists & Tapes",
			URL:         "https://mixtapes.lmorchard.com/",
			Icon:        "📼",
			HueVar:      "var(--hue-rose)",
		},
		{
			Slug:        "old-toots",
			Title:       "Old Toots",
			Description: "Fediverse Archive",
			URL:         "https://old-toots.lmorchard.com/",
			Icon:        "🦴",
			HueVar:      "var(--hue-purple)",
		},
		{
			Slug:        "sketches",
			Title:       "Sketches",
			Description: "Generative Art Gallery",
			URL:         "https://sketches.lmorchard.com/",
			Icon:        "🎨",
			HueVar:      "var(--hue-lime)",
		},
	}
}

// OutpostNav returns the HTML for the shared outpost dropdown navigation menu.
// currentSlug marks the current site with the 'active' class (e.g. "blog", "links", "apex").
func OutpostNav(currentSlug string) template.HTML {
	var b strings.Builder
	b.WriteString(`<details class="outpost-menu" data-pagefind-ignore>
  <summary class="outpost-menu-button" title="L.M. Orchard Outpost Network">
    <span class="outpost-badge">🌐</span>
    <span class="outpost-label">Outposts</span>
    <span class="outpost-arrow" aria-hidden="true">▾</span>
  </summary>
  <div class="outpost-dropdown">
    <div class="outpost-dropdown-header">L.M. Orchard Network</div>
    <ul class="outpost-list">
`)
	for _, o := range AllOutposts() {
		activeClass := ""
		if o.Slug == currentSlug {
			activeClass = " active"
		}
		b.WriteString(fmt.Sprintf(`      <li>
        <a href="%s" class="outpost-item%s" style="--site-hue: %s">
          <span class="outpost-item-icon">%s</span>
          <span class="outpost-item-text">
            <span class="outpost-item-title">%s</span>
            <span class="outpost-item-desc">%s</span>
          </span>
        </a>
      </li>
`, template.HTMLEscapeString(o.URL), activeClass, o.HueVar, o.Icon, template.HTMLEscapeString(o.Title), template.HTMLEscapeString(o.Description)))
	}
	b.WriteString(`    </ul>
  </div>
</details>`)
	return template.HTML(b.String())
}

// FaviconHTML returns the canonical link tags for the avatar favicon across all outposts.
func FaviconHTML() template.HTML {
	return template.HTML(`<link rel="shortcut icon" href="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=16" />
<link rel="icon" type="image/png" sizes="32x32" href="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=32" />
<link rel="icon" type="image/png" sizes="192x192" href="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=192" />
<link rel="apple-touch-icon" href="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=180" />`)
}

// SiteBranding returns the HTML lockup for the site header with the avatar, signature glyph, title, and network label.
func SiteBranding(currentSlug, title, homeHref string) template.HTML {
	if homeHref == "" {
		homeHref = "/"
	}
	var glyph string
	for _, o := range AllOutposts() {
		if o.Slug == currentSlug {
			glyph = o.Icon
			break
		}
	}
	glyphSpan := ""
	if glyph != "" {
		glyphSpan = fmt.Sprintf(`<span class="site-glyph">%s</span> `, glyph)
	}
	return template.HTML(fmt.Sprintf(`<div class="site-branding">
  <a href="https://lmorchard.com/" class="site-avatar-link" title="Les Orchard (lmorchard.com)">
    <img class="site-avatar" src="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=80" alt="Les Orchard" width="38" height="38" />
  </a>
  <div class="site-title-group">
    <a class="site-title" href="%s">%s%s</a>
    <span class="site-network-label"><a href="https://lmorchard.com/">Les Orchard</a> · Outpost Network</span>
  </div>
</div>`, template.HTMLEscapeString(homeHref), glyphSpan, template.HTMLEscapeString(title)))
}

// CSS returns the shared outpost stylesheet as trusted template.CSS for inlining
// into a <style> block. The trailing newline is trimmed so template indentation
// controls the final closing tag placement.
func CSS() template.CSS {
	return template.CSS(strings.TrimRight(outpostCSS, "\n"))
}

// MazeJS returns the 10 PRINT SVG maze background generator as trusted template.JS
// for inlining into a <script type="module"> block.
func MazeJS() template.JS {
	return template.JS(strings.TrimRight(mazeJS, "\n"))
}

// RawCSS returns the raw unescaped CSS string for non-html/template consumers.
func RawCSS() string {
	return outpostCSS
}

// RawMazeJS returns the raw unescaped JavaScript string for non-html/template consumers.
func RawMazeJS() string {
	return mazeJS
}

//go:generate go run ./cmd/fragments

// OutpostNavHTML returns the outpost dropdown navigation as a plain string,
// marking the current site active. Same markup as OutpostNav but without the
// template.HTML wrapper, for non-Go consumers that render fragments to disk.
func OutpostNavHTML(currentSlug string) string {
	return string(OutpostNav(currentSlug))
}

// SiteBrandingHTML returns the mini-masthead lockup as a plain string for
// non-Go consumers. Same markup as SiteBranding.
func SiteBrandingHTML(currentSlug, title, homeHref string) string {
	return string(SiteBranding(currentSlug, title, homeHref))
}

// FaviconHTMLStr returns the canonical favicon link tags as a plain string.
func FaviconHTMLStr() string {
	return string(FaviconHTML())
}
