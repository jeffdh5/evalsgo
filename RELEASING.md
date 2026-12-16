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
- patches and minors: tagged automatically when a bot PR merges
- majors: only from a human design pass, started with `/release major` by a maintainer
- a bot PR that turns out breaking doesn't merge into the current major. it gets parked for the next design pass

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

## where we are now
- `v0.x`: no compat promise yet (Go's convention for v0)
- **`v1.0.0` = the first human design pass.** after that, majors follow the rules above
