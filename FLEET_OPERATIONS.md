# Outpost Fleet Operations & Architecture

This document is the operational source of truth for the constellation of personal web outposts unified by `outpost-design`.

---

## 1. The Outpost Constellation

Each outpost is an autonomous project with its own engine and repository, connected by a shared design language, token contract, and navigation mesh.

| Slug | Domain | Emoji | Accent Hue | Purpose | Engine & Repository | Publisher / Trigger | Edge Destination |
|---|---|:---:|:---:|---|---|---|---|
| `apex` | **`lmorchard.com`** | `🧾` | `--hue-purple` (`#bd93f9`) | Personal apex, vitality log, outposts directory | Go SSG (`lmorchard/lmorchard.com`) | Cron hourly on `myriad-docker` | `aerostat02` static root (`/srv/www/lmorchard.com`) |
| `blog` | **`blog.lmorchard.com`** | `📝` | `--hue-amber` (`#ffb86c`) | Long-form essays, weeknotes, archives | Go Easy-Blog Oven v2.0 (`lmorchard/blog.lmorchard.com`) | GitHub Actions on push to `main` | AWS S3 + CloudFront CDN |
| `links` | **`links.lmorchard.com`** | `🗃️` | `--hue-cyan` (`#8be9fd`) | Linkding bookmarks archive, timeline, tags, search | Go SSG (`lmorchard/linkding-ssg`) | Cron hourly on `myriad-docker` | `aerostat02` static root (`/srv/www/links.lmorchard.com`) |
| `tools` | **`tools.lmorchard.com`** | `🧰` | `--hue-crimson` (`#ff5555`) | In-browser HTML widgets, utilities, and repo links | Go SSG (`lmorchard/tools.lmorchard.com`) | Cron hourly on `myriad-docker` | `aerostat02` static root (`/srv/www/tools.lmorchard.com`) |
| `wishlist` | **`wishlist.lmorchard.com`** | `🎁` | `--hue-yellow` (`#f1fa8c`) | Hardware parts, tools, books, and vintage wants | Go SSG (`lmorchard/linkding-wishlist-ssg`) | Cron hourly on `myriad-docker` | `aerostat02` static root (`/srv/www/wishlist.lmorchard.com`) |
| `mixtapes` | **`mixtapes.lmorchard.com`** | `📼` | `--hue-rose` (`#ff79c6`) | Curated playlists, audio tapes, mosaic album art | Python BYOM (`lmorchard/byom` / `docker/mixtapes`) | Cron hourly on `myriad-docker` | `aerostat02` static root (`/srv/www/mixtapes.lmorchard.com`) |
| `old-toots`| **`old-toots.lmorchard.com`**| `🦴` | `--hue-purple` (`#bd93f9`) | Fossilized fediverse archive of past Mastodon posts | Rust (`lmorchard/fossilizer`) | Cron hourly on `myriad-docker` | `aerostat02` static root (`/srv/www/old-toots.lmorchard.com`) |
| `sketches` | **`sketches.lmorchard.com`** | `🎨` | `--hue-lime` (`#50fa7b`) | Web-tech & generative-art sketch gallery (frozen artifacts) | Node SSG (`lmorchard/sketches`) | Manual via `outpost-publish` from `myriad-docker` | `aerostat02` static root (`/srv/www/sketches.lmorchard.com`) |

---

## 2. Infrastructure & Edge Integration (`lmorchard-homelab`)

The public edges and static hosting boundaries are configured in the private infrastructure repository **`lmorchard-homelab`** (`inventory/group_vars/web.yml` and `roles/staticsites`).

### Restricted `rrsync` Jails on `aerostat02`
For sites published to `aerostat02`, Caddy serves files from `/srv/www/<domain>`. Deploy access uses OpenSSH forced commands via `/usr/bin/rrsync`:
```
command="/usr/bin/rrsync /srv/www/<domain>",restrict ssh-ed25519 AAAAC3... <label>
```
1. **Empty Target Path**: Because `rrsync` confines the transfer root directly to `/srv/www/<domain>`, the rsync destination after the host colon is empty (`webdeploy@aerostat02.lmorchard.com:`).
2. **Mandatory Flags**:
   - Always use `-rltvz --omit-dir-times`.
   - Never use `-p` or `-a`: `/srv/www/<domain>` is owned by `root:webdeploy`, so `webdeploy` cannot set permissions or times on the directory root itself (which produces exit code 23).
   - Use `--delete` to prune removed pages, but pair with caution (see Section 4).

### The Deploy Key Isolation Rule (`IdentitiesOnly=yes`)
**Critical Failure Mode**: Because `aerostat02` determines which directory to write to based on which public key matches in `authorized_keys`, deploying without an explicit key or letting SSH fall back to agent keys will authenticate using the wrong key and wipe another site's directory.

**Standard Deploy Command Shape**:
```bash
# Verify explicit key exists before invoking rsync
test -f "$DEPLOY_KEY" || { echo "ERROR: deploy key $DEPLOY_KEY missing"; exit 1; }

rsync -rltvz --omit-dir-times --delete \
  -e "ssh -i $DEPLOY_KEY -o IdentitiesOnly=yes -o StrictHostKeyChecking=no" \
  ./dist/ webdeploy@aerostat02.lmorchard.com:
```

---

## 3. Shared Design Contracts

### Measure & Sheet Geometry
- **Default Measure**: All outpost sites use `--sheet-max-width: 1100px;`.
  - In an 1100px sheet (`56px 60px` padding), the inner 980px width accommodates a full branding lockup on the left and a 4–5 item navigation menu on the right on a single horizontal row without line breaks.
- **The Flagship Exception**: `blog.lmorchard.com` does not use `.sheet`. It retains its native 12-fraction CSS grid, breakout columns (`.wide`, `.fullwidth`), and open cream paper canvas.

### Mini-Masthead Branding (`SiteBranding`)
Every outpost header features an Option A mini-masthead lockup generated via `design.SiteBranding(slug, title, homeHref)`:
```html
<div class="site-branding">
  <a href="https://lmorchard.com/" class="site-avatar-link" title="Les Orchard (lmorchard.com)">
    <img class="site-avatar" src="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=80" alt="Les Orchard" width="38" height="38" />
  </a>
  <div class="site-title-group">
    <a class="site-title" href="/"><span class="site-glyph">🧰</span> tools.lmorchard.com</a>
    <span class="site-network-label"><a href="https://lmorchard.com/">Les Orchard</a> · Outpost Network</span>
  </div>
</div>
```
- **Rules**:
  - Avatar is 38x38px with `border-radius: 4px`, a 1px border (`var(--theme-border)`), and links to `https://lmorchard.com/`.
  - `.site-title` is strictly `font-size: 1.25rem` (20px) Bitter bold.
  - `.site-network-label` is 11px JetBrains Mono in `var(--theme-text-faint)`.
  - `.site-title` and `.site-network-label` enforce `white-space: nowrap;` and `.site-branding` enforces `flex-shrink: 0;` to prevent awkward staircase line breaking on responsive views.

### Outposts Dropdown Menu (`OutpostNav`)
Rendered via `design.OutpostNav(currentSlug)`:
- Pure semantic HTML disclosure (`<details class="outpost-menu">` and `<summary>`).
- Zero-JS native dropdown with optional Escape and click-outside dismiss listeners.
- Strictly left-aligned popup menu with signature emoji and site descriptions.

### Favicon Normalization (`FaviconHTML`)
Rendered via `design.FaviconHTML()`:
```html
<link rel="shortcut icon" href="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=16" />
<link rel="icon" type="image/png" sizes="32x32" href="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=32" />
<link rel="icon" type="image/png" sizes="192x192" href="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=192" />
<link rel="apple-touch-icon" href="https://www.gravatar.com/avatar/b45c48fc9e05922e2f368a9d7d7d8de1?s=180" />
```

---

## 4. Resilience & Static Generation Rules

### Fail-Closed vs. Fail-Open Anti-Patterns
When a static generator compiles dynamic upstream data (Linkding bookmarks, Spotify playlists, RSS feeds) into static HTML:
- **Never publish a truncated site with `--delete`**: If an upstream API times out or errors, the build must either **abort before rsync** or fall back to the last known good local cache.
- Falling back to an empty dataset while invoking `rsync --delete` erases production data.

### Browser Cache Busting
Browsers cache CSS and favicons aggressively:
- When rolling out template changes that introduce new CSS classes (`.site-branding`, `.outpost-menu`), always bump the cache query string on referenced stylesheet tags (e.g. `<link rel="stylesheet" href="/style.css?v=N">`).
- Standalone CSS files imported via `@import url("./outpost.css")` must also include version parameters (`@import url("./outpost.css?v=N");`).

---

## 5. Rollout Playbook for Fleet-Wide Changes

When making an update to `outpost-design` (tokens, measure, navigation, or branding):

1. **Update and Tag in `outpost-design`**:
   - Edit `outpost.css` or `design.go`.
   - Run `go vet ./...` and verify changes.
   - Commit, tag semantic release (`vX.Y.Z`), and push to GitHub.
2. **Update Go SSGs**:
   - For `tools`, `links`, `wishlist`, `lmorchard.com`:
     ```bash
     go get github.com/lmorchard/outpost-design@vX.Y.Z
     go build -o ...
     ```
3. **Update Non-Go Projects**:
   - For `fossilizer` (`old-toots`) and `byom` (`mixtapes`):
     - Copy updated `outpost.css` into their themes / scripts directories.
     - Bump stylesheet query strings (`?v=N`) in layout templates.
4. **Deploy and Verify**:
   - Stagger builds to prevent CPU spikes on `myriad-docker`.
   - Verify layout and computed styles live in browser (50px–51px header height, level navigation, correct favicons).
