# outpost-design

Shared design language, custom property tokens, base typography, and background patterns for `lmorchard.com` outposts.

## Architecture

The system is structured in 5 strict layers where lower layers never depend on higher layers:

| Layer | Responsibility | Scope |
|---|---|---|
| **0. Assets** | Font definitions (`Bitter`, `JetBrains Mono`) | Shared files / references |
| **1. Tokens** | Custom property contracts (`--theme-*`, `--hue-*`, `--font-*`) | Shared names, per-site values |
| **2. Elements** | Base prose rules (`p`, `a`, `h1`-`h6`, `code`, `hr`, `:focus-visible`, reduced-motion) | Shared |
| **3. Components** | Cards, badges, section headers, entry streams | Shared markup patterns |
| **4. Layout** | Sheet widths, grids, media queries, columns | **Per-site** (never shared) |

### Inlining over CDN

Assets from this repository are consumed at **build time** and inlined into generated HTML.
This ensures:
- Zero extra render-blocking network requests.
- No cross-origin `SecurityError` when browser theme scripts inspect `document.styleSheets`.
- Independence: every outpost remains an autonomous static site that renders even if external infrastructure is down.

## Palette Contract

Each outpost inherits common semantic roles but specifies its identifying hue:

- **Surface tokens**: `--theme-bg`, `--theme-sheet-bg`, `--theme-sheet-edge`, `--theme-surface-well`, `--theme-card-bg`, `--theme-card-hover-bg`
- **Text tokens**: `--theme-text`, `--theme-text-muted`, `--theme-text-faint`
- **Border tokens**: `--theme-border`, `--theme-border-subtle`
- **Accent tokens**: `--theme-accent`, `--theme-accent-hover`
- **Semantic hues**:
  - `--hue-amber`: Blog (`blog.lmorchard.com`)
  - `--hue-cyan`: Links (`links.lmorchard.com`)
  - `--hue-rose`: Mixtapes (`mixtapes.lmorchard.com`)
  - `--hue-yellow`: Wishlist (`wishlist.lmorchard.com`)
  - `--hue-crimson`: Tools (`tools.lmorchard.com`)
  - `--theme-accent` (violet): Fediverse archive (`old-toots.lmorchard.com`)
  - `--hue-lime`: Code & BBS (`bbs.decafbad.com`)

All alpha variants and tinting derive dynamically using CSS `color-mix()`:
```css
border-color: color-mix(in srgb, var(--hue-cyan) 40%, transparent);
background: color-mix(in srgb, var(--hue-cyan) 10%, transparent);
```

## Go Usage

In your static site generator:

```go
import "github.com/lmorchard/outpost-design"

type TemplateData struct {
    DesignCSS template.CSS
    DesignJS  template.JS
}

data := TemplateData{
    DesignCSS: design.CSS(),
    DesignJS:  design.MazeJS(),
}
```

In your HTML template:

```html
<head>
  <style>
{{ .DesignCSS }}
  </style>
</head>
<body>
  ...
  <script type="module">
{{ .DesignJS }}
  </script>
</body>
```

## Static / Non-Go Usage

The compiled `outpost.css` and `maze.js` files are published at the repository root and can be bundled or copied directly into static build pipelines (`fossilizer`, custom scripts).

### Shared HTML fragments (nav, branding, favicon)

For sites that are not Go SSGs, the network navigation, mini-masthead branding,
and favicon tags are published as static HTML fragments under `fragments/<slug>/`:

- `nav.html` — the Outposts dropdown, with the current site marked `active`
- `branding.html` — the mini-masthead lockup (avatar, glyph, title, network label)
- `favicon.html` — the canonical favicon link tags

These are generated from the single `AllOutposts()` source of truth. To
regenerate every fragment after changing the network list:

```bash
go generate ./...   # or: go run ./cmd/fragments
```

A non-Go site vendors the fragments it needs by copying
`fragments/<its-slug>/*.html` into its build pipeline. Because the fragments
are committed, a consumer never needs Go installed to pick up network changes —
it just re-vendors the updated fragment files.

## Fleet Operations & Architecture

For the complete map of the 7 outpost stations, infrastructure integration with `lmorchard-homelab`, edge deployment key isolation rules, and multi-site rollout playbooks, see [FLEET_OPERATIONS.md](./FLEET_OPERATIONS.md).
