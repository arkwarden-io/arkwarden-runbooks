# Emergency release

How a security fix ships from this repository without waiting for the normal release cadence. Response targets and
how to report a vulnerability are in [SECURITY.md](SECURITY.md).

1. **Keep it private.** Open a draft security advisory for the report in this repository (**Security → Advisories →
   New draft security advisory**), and request a CVE from it if one applies. Prepare the fix in the advisory's
   temporary private fork. Actions don't run there, so run the tests locally.
2. **Fix PR.** When the fix is ready, open it against `main` as a `fix:` commit (never `fix!:`, which the
   title check refuses; if it changes behaviour users rely on, say in the pull request what they must change). release-please makes the next release a patch release. Every required check runs, as on any pull request; none is skipped. Merge it as soon as
   they pass, to keep the window between the public fix and the release short.
3. **Dependency cooldowns don't hold a fix back.** The cooldowns in `.github/dependabot.yml` delay only
   Dependabot's version updates. Dependabot security updates ignore them, and the fix PR can bump any
   dependency by hand.
4. **An upstream fix less than 24 hours old.** Go modules have no install-time age gate here. Take the upstream
   fix as an exact version in `go.mod`, check its `go.sum` hashes come from the module proxy, and that `govulncheck ./...` is clean, and say in
   the fix PR that the version is newer than the usual cooldown.
5. **Release.** Run `release-please.yml` by hand (Actions → Run workflow) to open or refresh the release pull
   request, merge it, then run `release-please.yml` again to cut the tag and the GitHub release. The tag starts
   `release.yml`, which builds the archives, signs the checksums with cosign, attests their build provenance and
   attaches them to the release. `action-release.yml` then runs the Action against the new release.
6. **Check what shipped.** `gh attestation verify <archive> --repo arkwarden-io/arkwarden-runbooks` passes, the
   signed checksums verify with cosign, and `action-release.yml` passed for the new tag.
7. **Publish the advisory.** Publish the draft advisory, naming the fixed version and its commit SHA. Published advisories reach
   the GitHub Advisory Database, which drives Dependabot alerts for everyone who depends on this module and its Action.
8. **Tell users who pin.** Workflows that pin the Action to a commit SHA or an exact tag keep the old one: the advisory gives the new release's commit SHA.
