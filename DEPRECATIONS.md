# deprecations

the bot deprecates, a human removes. every deprecated identifier gets an entry here. the
`Deprecation review` issue is rebuilt from this file monthly (and on demand), and that's where
you decide: remove it, undeprecate it, or leave it. see RELEASING.md.

entry format (the bot fills it in; `status` is yours to change):

    ## Identifier
    - since: v0.4.0 (the first release where it's deprecated)
    - upstream: <commit> <what upstream did>
    - why: one line
    - replacement: NewThing | none (planned removal)
    - affects: other exported identifiers that depended on it, and what happened to each
    - status: deprecated | kept (human, <date>) | removed (human, <version>)

---

(none yet)
