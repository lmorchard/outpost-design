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
	"html/template"
	"strings"
)

//go:embed outpost.css
var outpostCSS string

//go:embed maze.js
var mazeJS string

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
