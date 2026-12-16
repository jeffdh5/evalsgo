# contributing to evalsgo

tl;dr: **humans own the design, the agent writes the code.** the agent proposes, you decide. silence counts as a yes for routine stuff, never for removals.

## who does what
- **the agent (rfcbot):** follows the reference Python SDK, ports each change, writes the RFCs, tests and sync notes, and answers review feedback. it never decides public API on its own when someone has objected
- **maintainers (repo collaborators):** own every design call. you steer by commenting on bot PRs, approving, holding, or closing them
- **everyone else:** open an issue. your input reaches the agent once a maintainer picks it up in a PR comment (see "who counts" below)

## how humans drive the design
- **RFC PRs are where design happens.** anything that adds, removes or renames public API shows up as an RFC in `rfcs/` before any code. read it like a design doc
  - disagree with a name, shape or default? say what you want instead and why. the agent revises the RFC and the 72h window restarts
  - want something bigger? `/rfc hold`, then talk it out in the PR. `/rfc resume` when you're done
  - think it shouldn't exist in Go at all? close the RFC. the bot skips that upstream change and logs it in `SKIPPED.md`
- **review the needs-human list, not every line.** each RFC and `DECISIONS.md` mark the calls the agent wasn't sure about. those are the ones that need you
- **a human decision is final.** when you settle a ledger entry, edit it to `status: human: <choice>`. the agent never re-decides those
- **want a design change the upstream didn't make?** open a PR yourself (an RFC in `rfcs/` plus code, or RFC only). the bot only manages its own PRs, so yours goes through normal review
- **taste disagreements go upstream to the skill.** if you think a rule is wrong for everyone, not just evalsgo, open an issue on [go-sdk-factory](https://github.com/jeffdh5/go-sdk-factory) so it gets a `RATIONALE.md` entry instead of a one-off exception

## what silence means
- sync PRs (no new public surface): merged after 24h with no unresolved feedback
- RFC PRs: accepted after 72h with no unresolved feedback
- **v0:** breaking changes merge on silence like anything else, but they're marked with a `!` in the title (`refactor!: …`) and a `breaking` label, so read those ones
- **v1+:** the bot never removes public API. upstream removals become deprecations, and removing them is a human call in the monthly `Deprecation review` issue. a bot PR CI measures as breaking needs `/rfc approve` or an approving review (see RELEASING.md)
- one bot PR is open at a time, so a held PR pauses everything behind it. that's on purpose

## commands (maintainers only)
- `/rfc approve`: accept now
- `/rfc hold` / `/rfc resume`: pause / unpause the window
- any other comment: feedback the agent must address

## who counts
- only comments and reviews from the repo **owner, members and collaborators** reach the agent or move a PR. everything else is ignored by the bot, on purpose: this is a public repo and the agent edits code
- outside contributors: you're welcome, just go through an issue or your own PR. a maintainer can quote your suggestion in a bot PR to put it in front of the agent

## expectations for maintainers
- read the RFC and its needs-human list before the window ends if you care about the outcome. lazy consensus only works if the people who'd object actually look
- before approving, check that the diff doesn't add dependencies (`go.mod`), network calls, `os/exec`, `unsafe` or file writes the upstream change doesn't explain
- use `/rfc hold` if you're out and something big is open, rather than letting the clock run

## versions
- the agent ships patches and minors. breaking changes wait for a **human design pass** and ship as a new major (`/v2`, `/v3`…). design suggestions from issues and outside RFCs get folded in there. details: [RELEASING.md](RELEASING.md)
