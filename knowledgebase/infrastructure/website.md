# Website (xolang.dev)

Last verified: 2026-10-10

The site is a separate repo (decision 0139),
[github.com/xo-lang/xolang.dev](https://github.com/xo-lang/xolang.dev),
locally at `~/godev/claude-space/xolang/website`. Its `README.md` has the
full layout.

Live at https://xolang.dev since 2026-10-10: GitHub Pages from Actions,
custom domain `xolang.dev`, HTTPS enforced (certificate approved, expires
2027-01-08, renewed by GitHub). DNS at Namecheap: A records on `@` to
185.199.108.153, .109, .110, .111.153 and `www` CNAME `xo-lang.github.io.`;
`http://` and `www` redirect 301 to `https://xolang.dev/`. The other four
domains (decision 0135) still show Namecheap's default 302 to `www`; their
301 redirects to `https://xolang.dev` are pending.

| Task | Command (in the site repo) |
|---|---|
| Install Hugo | `CGO_ENABLED=0 GOBIN=$PWD/.tools/bin go install github.com/gohugoio/hugo@v0.167.0` (no Homebrew bottle on macOS 27) |
| Preview | `.tools/bin/hugo server` (http://localhost:1313) |
| Build | `.tools/bin/hugo --gc --minify` into `public/` |
| Pull spec, release notes, and diagnostic code pages from this repo | `python3 scripts/sync-content.py` (default `../xo`, the checkout next to the site in `xolang/`, or `$XO_REPO`; runs that checkout's `bin/xo` for `xo explain --json` unless `$XO` is set; a section added to a release's post after the release goes in the site's `extra/changelog/vX-Y-Z.md`, inserted before the post's first `###` heading, never into the released CHANGELOG section; last verified 2026-11-03) |
| Re-verify the tour's programs and record their output | `XO=path/to/xo scripts/check-examples.sh` (each `examples/tour/*` must check, run, and pass `xo test`; each `examples/mistakes/*` must fail `xo check`) |
| Check no page is future dated | `scripts/check-future.sh` (`HUGO=` names the hugo binary; pages.yml runs it before the build; gotchas/hugo-future-dated-pages.md; last verified 2026-11-16) |
| Check page names are in sentence case | `scripts/check-titles.sh` (pages.yml runs it with `scripts/test-check-titles.sh`; owner 2026-12-10, task #1906): a capitalized word in a docs title or linkTitle fails unless it is a proper noun or code name on the script's `ALLOW` list; the site README's "Page names" has the rule, and the spec pages' names come from this repo's spec/*.md H1s and sync-content.py |
| Publish | push to `main`; `.github/workflows/pages.yml` deploys to GitHub Pages. A deploy that timed out is retried with `gh workflow run pages.yml -R xo-lang/xolang.dev --ref main`, not `gh run rerun` (gotchas/pages-rerun-cancelled.md) |
| Rebuild the playground's WebAssembly (after compiler, std/rt, or Go changes) | `python3 scripts/build-playground.py` (infrastructure/playground.md) |
| Change the orange announcement bar | `params.announcement` in `hugo.toml` |
| Analytics | Cloudflare Web Analytics (owner, 2026-10-25): the beacon in `layouts/baseof.html`, its public site token in `params.cfBeaconToken` (empty turns it off); no cookies; `/play/` is excluded (its CSP blocks outside scripts); the dashboard is in the owner's Cloudflare account under Web Analytics. Last verified: 2026-10-25 |

What comes from this repo: `spec/core.md`, `spec/std.md`, each
`## vX.Y.Z (date)` section of `CHANGELOG.md` (one blog post per release),
and one page per diagnostic code (the spec's 10.6 table plus
`xo explain --json`, so explain texts are public; placeholders like
`<dir>` are escaped by the script). The tour (12 steps) is hand written in
the site repo; after a language change, rerun `check-examples.sh` there.
The source repo is announced as "not public yet" until
`params.sourcePublic = true` in `hugo.toml`.
Keep that heading format, and keep `<...>` code spans on one line in the
spec (gotcha spec-markdown-html-tag-line-start). Agents can read
`/llms.txt` and any page as Markdown at `<page>/index.md`. Pages also include
a FAQ (`content/docs/faq.md`), an intro post, and the playground at `/play/`
(decision 0144). Xo code blocks are highlighted with Chroma's Rust lexer
(`layouts/_markup/render-codeblock-xo.html`).
