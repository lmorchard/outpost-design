# Token role analysis — apex × blog

Empirical role inventory for the shared token layer (Layer 1). Derived by
enumerating what each site actually uses, not by designing a scheme in the
abstract. Read-only analysis; no site has been modified.

## Method

- Apex: every color literal in `templates/index.html` lines 28–792 (41 distinct).
- Blog: every color literal across `content/public/css/*.css` (~20 distinct).
- Roles below are the union. A role used by only one site is marked as such and
  belongs in that site's local file, not the shared layer.

## The finding that shapes the vocabulary

The two sites model **the sheet differently**, and both are correct:

| | field (behind pattern) | sheet (prose surface) |
|---|---|---|
| Apex | `--bg: #181622` | `--sheet-bg: #221f30` — a *lighter panel* |
| Blog | `--theme-background-color` | **same value**, distinguished only by hairline edge + shadow |

The apex sheet reads by *tonal contrast*; the blog sheet reads by *edge and
shadow* ("a print resting on the desk"). So `--sheet-bg` and the page background
are **two separate roles**, not one. The blog sets them equal; the apex sets them
apart. That is a values difference, not a vocabulary conflict — exactly what
"shared names, per-site values" is for.

Corollary: a shared layer must never assume `sheet === field` *or*
`sheet !== field`.

## Colour roles

### Surface

| Role | Apex | Blog | Note |
|---|---|---|---|
| `--theme-bg` | `#181622` | `rgba(242,240,235,1)` / dark `#1a1816` | the field behind the pattern |
| `--theme-bg-transparent` | — | `rgba(242,240,235,0.7)` | sticky header/footer overlay. Blog-only today; the apex has no sticky header. Keep in shared set — cheap, likely wanted later. |
| `--theme-sheet-bg` | `#221f30` | = `--theme-bg` | see finding above |
| `--theme-sheet-edge` | `#38344e` | `color-mix(border 18%)` | |
| `--theme-raised-bg` | **9 literals** — `#191624`, `#110f18`, `#14111f`, `#221f30`, plus `rgba(30,26,42,.45/.65)`, `rgba(45,38,64,.6/.7)`, `rgba(20,18,28,.6)` | — | **biggest collapse available.** All nine are "a well set into the sheet." |
| `--theme-highlighted-bg` | — | `#e4e0d6` / dark `#332f2a` | Blog-only. |

### Ink

| Role | Apex | Blog |
|---|---|---|
| `--theme-text` | `#f8f8f2` | `#26221c` / dark `#e6e1d8` |
| `--theme-text-muted` | `#b9b5ce` | derived: `color-mix(text 65–70%)` |
| `--theme-text-faint` | `#797593` | derived: `color-mix(text 65%)` |

The apex hardcodes muted/faint; the blog derives them from text. **Adopt the
blog's derivation** — it makes any new palette cost 3 values instead of 5.

### Line

| Role | Apex | Blog |
|---|---|---|
| `--theme-border` | `#353147` | `#6b6355` / dark `rgba(230,225,216,.55)` |
| `--theme-border-subtle` | `#292639` | derived 25–40% |

Apex also uses `rgba(248,248,242,0.35)` for one podcast link underline — a
one-off, not a role.

### Accent

| Role | Apex | Blog |
|---|---|---|
| `--theme-link` | `--accent-cyan` `#8be9fd` | `#0c5a72` / dark `#7fc3d6` |
| `--theme-accent` | `#bd93f9` (violet) | **none** |
| `--theme-accent-hover` | `#ff79c6` (pink) | **none** |

**Notable: the blog has no brand accent.** Its identity is warm temperature, not
a hue. The apex's violet *is* its identity. So "one accent per site as an
identifier" needs the blog to either gain an accent or identify by temperature.
Its teal link colour (`#0c5a72` / `#7fc3d6`) is the natural candidate.

### Semantic hues (apex-only, but the *system* is worth sharing)

The apex's six-accent set doubles as info design — outpost emblems and log
source labels use the same six values:

| Hue token | Value (dark) | Means |
|---|---|---|
| `--hue-violet` | `#bd93f9` | fediverse / old-toots |
| `--hue-cyan` | `#8be9fd` | links |
| `--hue-amber` | `#ffb86c` | blog |
| `--hue-lime` | `#50fa7b` | github / bbs |
| `--hue-yellow` | `#f1fa8c` | podcast / wishlist |
| `--hue-crimson` | `#ff5555` | youtube |
| `--hue-rose` | `#ff79c6` | hover |

Name them by **hue, not by source** — `--source-blog` in a shared file is
meaningless to five sites. Sites map hue → meaning locally.

**Hard constraint:** these six values are tuned for a dark field. `#f1fa8c` on
the blog's `#f2f0eb` cream is illegible. A light-theme accent set is 6 values
that must be *designed*, not reused. This is why palette harmonization is a
later, separate job.

### Tag

| Role | Apex | Blog |
|---|---|---|
| `--theme-tag-bg` | `#2d293e` | derived from border 40% |
| `--theme-tag-text` | `#d4d0ea` | — |

### Shadow

| Role | Apex | Blog |
|---|---|---|
| `--theme-sheet-shadow` | `0 16px 40px rgba(0,0,0,.5), 0 2px 8px rgba(0,0,0,.3)` | `0 0 2.5em rgba(0,0,0,.07)` / dark `.35` |
| `--theme-shadow-sm` | `0 4px 12px rgba(0,0,0,.4)`, `0 4px 10px rgba(0,0,0,.25)` (2 more literals) | `0 2px 6px rgba(0,0,0,.16)` |
| `--theme-shadow-raised` | `rgba(0,0,0,.25)` variants | — |

Apex has 5 shadow literals across 3 conceptual roles; blog has 2 tokens. Adopt
blog's naming, absorb apex's stronger values as the dark-theme override.

## Non-colour tokens

| Role | Apex | Blog | Action |
|---|---|---|---|
| `--font-serif` | `'Bitter'` | `"Bitter"` | same font. Blog self-hosts; apex uses Google CDN → **adopt blog's woff2** |
| `--font-mono` | JetBrains Mono (Google CDN) | system mono stack | apex needs the webfont; blog's stack is a fallback. Shared: declare mono stack, let apex add the face. |
| `--font-size-base` | `17px` | `17px` | **already identical** |
| `--line-height` | `1.68` (unitless ✓) | `calc(17px * 1.65)` (a **length**) | **blog is wrong here** — see below |
| `--measure` | `820px` box / 60px pad ≈ 700px | `70ch` ≈ 654px | different; layer 4, not shared |

### `--theme-line-height` is a length, not a ratio — bug

`blog/.../base-vars.css:5` — `--theme-line-height: calc(var(--theme-font-size) * 1.65)`
resolves to `28.05px`, a **fixed length**, and it inherits to every descendant.
So `.meta { font-size: 0.8em }` renders 13.6px text on 28.05px leading — ratio
2.06, not 1.65. Someone already noticed: `content-grid.css:57` hand-compensates
with `calc(var(--theme-line-height) * 0.85)`.

Fix: unitless `1.65`. One line, repairs every site at once. Unitless inherits as
a *ratio* and recomputes per font-size, which is what was intended.

## Collapse tally

| | Literals | After tokens |
|---|---|---|
| Apex | 41 | ~17 tokens + `color-mix` derivations |
| Blog | ~20 | ~15 tokens |
| Shared vocabulary | — | ~22 roles |

Apex's 16 `rgba()` alpha variants collapse wholesale —
`rgba(139,233,253,0.4)` (×6) → `color-mix(in srgb, var(--hue-cyan) 40%, transparent)`.

## Open items for 1b

1. `--theme-raised-bg` collapses 9 apex literals to 1. Highest-value single change.
2. Adopt blog's `color-mix` derivation for muted/faint instead of hardcoded values.
3. `--hue-*` naming (not `--source-*`).
4. Blog needs an accent decision (teal? or temperature-as-identity?).
5. Apex's 3 shadow roles → blog's 2 names.
6. Blog line-height bug → unitless.

## Sources

- `lmorchard.com-repo/templates/index.html` lines 28–792
- `blog.lmorchard.com/content/public/css/*.css` (base-vars, elements, content-grid, header-footer, post-list, background-pattern, index.css)
