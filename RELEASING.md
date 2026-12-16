# releasing evalsgo

tl;dr: the agent ships patches and minors on its own. **majors are human design passes**, and we expect a lot of them. each major is a new import path (`/v2`, `/v3`, …), so old and new can live side by side and teams move when they want.

## the idea
- the agent will make design calls, and some will be wrong. that's expected, not a failure
- when one is wrong, a human decides: **bug fix or design fix?**
  - **bug fix:** patch. the agent can ship it
  - **design fix:** collect it for the next **human design pass**: fix the surface, close every related error at once, cut a new major
- every major is a human-blessed version of the SDK. it gets a little better each round

## what decides the version (measured, not guessed)
- CI runs `gorelease` / `apidiff` against the last tag on every PR. the tool says if the change is breaking, not the agent
- **patch** (`v1.4.2 → v1.4.3`): behavior or bug fix, exported API identical
- **minor** (`v1.4.3 → v1.5.0`): additive only (new funcs, options, fields)
- **major** (`v1 → v2`): anything apidiff calls breaking. **never automatic**

## who releases what
- patches and minors: tagged automatically when main moves (`.github/workflows/release.yml`, using `semver.sh` from go-sdk-factory). github release notes are generated from the merged PRs
- every PR gets a `semver:patch|minor|major` label from CI, with the apidiff report on majors
- **majors always need a human.** a PR labeled `semver:major` never merges on silence (rfcbot treats it like a removal), and main is never auto-tagged with a breaking change
- to cut a major after the design pass, a maintainer does one of these:
  - comment `/release major` on any issue or PR
  - or Actions → release → Run workflow → tick "cut the next major"
  - from v0 it tags `v1.0.0`. from v1+ it opens a PR that moves the import path to `/vN`; merging that PR tags `vN.0.0`

## how a major works in Go
- the module path gets a suffix: `github.com/jeffdh5/evalsgo/v2`. users change their import to opt in
- v1 and v2 can be imported in the same program, so a team can migrate one file at a time
- the design pass PR includes: an RFC listing every breaking change and why, a migration section in the CHANGELOG, and the decisions it closed in `DECISIONS.md`

## deprecate before you delete
- upstream removes or renames something → the Go side marks it `// Deprecated: use X.` in a minor (R28)
- the actual removal only happens in the next major
- so nobody gets a surprise break inside a major

## support
- **only the latest major follows upstream.** older majors are frozen: they keep working, they just stop getting new features
- older majors get a patch only for a security fix or a wire break where the old version stops working against the live API
- that matches how à la carte SDKs get used: teams pin a version that works and catch up when they choose

## where we are now: v0
- `v0.x` = no compat promise (Go's convention). the agent iterates freely and **breaking changes ship as minors** (`v0.3.0 → v0.4.0`), labeled `breaking` so they're easy to spot in the release notes
- patches and minors get tagged automatically, so keep throwing stuff at it
- **`v1.0.0` is the human gate**: when you're happy with the design, run `/release major`. from then on, breaking = major = needs a human, as described above
- one rule stays on even in v0: bot PRs that **remove or rename** something upstream removed still need an explicit `/rfc approve` (that's rfcbot's removal rule, not versioning)
