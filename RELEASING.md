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

## breaking vs behavior change vs bug fix
every bot PR sorts each change into one bucket, and breaking ones are loud:
- **BREAKING**: removes/renames/re-signs exported API, *or* changes behavior that was advertised (doc comments, README, API.md, examples)
- **behavior change**: different behavior that was never promised. called out, not breaking
- **bug fix**: now does what the docs already said
- **feature**: additive
- PR titles are conventional commits (`feat:`, `fix:`, `refactor:`…). breaking ones get a `!` (`refactor!: drop X`), a `breaking` label, and a `## Breaking changes` section with the migration. release notes come from PR titles, so the `!` shows there too
- two independent checks: apidiff in CI catches API breaks; the agent catches advertised-behavior breaks apidiff can't see

## v1+: the bot deprecates, a human removes
(in v0 the bot just removes things, see "where we are now")
- from v1.0.0 on, the bot **never** deletes, renames or re-signs exported API. CI enforces it: a bot PR apidiff calls breaking (`semver:major`) can't merge without a human
- upstream removes or renames something → the bot marks the Go side `// Deprecated: …` with either a replacement or "planned for removal", in a patch/minor
- it also **caps what depends on it**: every exported thing that takes, returns or only serves the deprecated one gets pointed at the replacement or deprecated too, so nothing new forces you onto it
- each one gets an entry in [DEPRECATIONS.md](DEPRECATIONS.md)
- **the removal gate is the deprecation review**: a `Deprecation review` issue, rebuilt monthly from DEPRECATIONS.md, lists every live deprecation with its age, replacement, what it affects, and how many public modules depend on this one (deps.dev). you go down the list and for each:
  - **remove it**: your own PR. it's breaking, so in v1+ it ships in the next major
  - **undeprecate it**: delete the `Deprecated:` paragraph, set `status: kept`
  - or leave it, and it shows up again next month

## support
- **only the latest major follows upstream.** older majors are frozen: they keep working, they just stop getting new features
- older majors get a patch only for a security fix or a wire break where the old version stops working against the live API
- that matches how à la carte SDKs get used: teams pin a version that works and catch up when they choose

## where we are now: v0
- `v0.x` = no compat promise (Go's convention). the agent iterates freely and **breaking changes ship as minors** (`v0.3.0 → v0.4.0`), labeled `breaking` so they're easy to spot in the release notes
- patches and minors get tagged automatically, so keep throwing stuff at it
- **`v1.0.0` is the human gate**: when you're happy with the design, run `/release major`. from then on, breaking = major = needs a human, as described above
- **breaking changes are fine in v0.** when upstream removes something, the bot removes it too rather than keeping dead API around. it's just marked with a `!` in the title (`refactor!: …`) + a `breaking` label and merges like anything else
