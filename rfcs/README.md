# how evalsgo changes

evalsgo is maintained by an AI agent, with humans reviewing the design. the alternative isn't a hand-crafted Go SDK: it's no Go SDK, or the raw REST API. this is how we keep a real one current anyway.

## the loop
- every 3 hours, a bot (`.github/workflows/rfcbot.yml`) checks the reference Python SDK ([googleapis/python-aiplatform](https://github.com/googleapis/python-aiplatform), `agentplatform/_genai/`) for new commits since `UPSTREAM.md`
- it handles one upstream change at a time, in order, and turns it into a pull request:
  - **nothing to port** (Python-only, outside our slice) → a small PR that just moves `UPSTREAM.md` and logs it in `SKIPPED.md`
  - **no new public surface** (wire, defaults, behavior) → a **sync PR**: the agent ports it, with tests
  - **adds, removes or renames public API, or upstream says it's breaking** → an **RFC PR**: the agent writes a design doc in this folder first. merging the RFC accepts the design, then the bot opens the implementation PR
- the agent follows the [go-sdk-taste skill](https://github.com/jeffdh5/go-sdk-factory/tree/main/skill) and logs every judgment call in the RFC or `DECISIONS.md`

## how a PR gets decided (lazy consensus)
- **comment** with any feedback: the agent addresses it (or explains why not), replies, and the review window restarts
- **`/rfc approve`** or an approving review: accepted now
- **`/rfc hold`**: paused until **`/rfc resume`**
- **no unresolved feedback when the window ends**: accepted and merged. windows: RFCs 72h, sync and implementation PRs 24h
- **removing or renaming public API needs an explicit approval.** silence never merges those; the bot nudges once when the window ends
- **closing an RFC without merging** declines it: the bot skips that upstream change and logs it in `SKIPPED.md`

## where the reasoning lives
- design decisions: the RFC files in this folder (one per change)
- smaller judgment calls: `DECISIONS.md`
- what changed and why for each sync: the PR description and `SYNC_NOTES.md`
