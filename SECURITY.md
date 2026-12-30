# Security policy

## Supported versions

Only the latest release gets security fixes: a fix comes in a new release, not as a patch to an older one. Prereleases and builds from `main` aren't supported. Upgrade to the latest release before reporting, if you can.

## Reporting a vulnerability

Please report vulnerabilities privately, and don't open a public issue. Use GitHub's private vulnerability reporting: [report a vulnerability](https://github.com/arkwarden-io/arkwarden-runbooks/security/advisories/new) (the repository's **Security → Report a vulnerability**), or email [security@arkwarden.io](mailto:security@arkwarden.io).

Include the affected version or commit, how to reproduce the issue, and its impact.

## What to expect

- **Acknowledgement** within 3 working days.
- **Triage and initial assessment** within 10 working days of the report.
- **Coordinated disclosure**: a fix in a new release and a GitHub security advisory, with a CVE where one
  applies, on a timeline agreed with you. Reporters are credited unless they ask not to be.

Once triaged, we aim to ship a fix within:

| Severity | Target |
| --- | --- |
| Critical: actively exploited, or exploitable without authentication | 7 days |
| High | 30 days |
| Medium | 90 days |
| Low | the next scheduled release |

These are targets from triage, not guarantees; if we are going to miss one, we tell you rather than let the
date pass quietly.

How a security fix is released without waiting for the normal cadence is in
[EMERGENCY-RELEASE.md](EMERGENCY-RELEASE.md).

## Safe harbour

If you make a good-faith effort to follow this policy while researching a vulnerability, we will not
pursue or support legal action against you, and we will work with you to understand and resolve the issue
quickly. Good faith means: only test against your own repositories and workflows, do not access, modify
or retain data that is not yours, give us reasonable time to fix before public disclosure, and stop as
soon as you have enough to write the report. If you are unsure whether something is in bounds, ask first
at <security@arkwarden.io>. Asking is always in bounds.

This is not a bug-bounty programme; we pay no monetary rewards.

## Scope

The tool reads a Terraform repository and writes documents; it calls no cloud. Its red lines are security properties, so a break of one is a vulnerability. In scope, for example:

- **Action input handling.** An input of the composite Action (`repo`, `inventory`, `graph`, `out`, `version`, `binary`, `pull-request-branch`, `cloud-url` and the rest) that escapes its checks: a path that leaves the workspace or follows a symbolic link, a value that injects shell or workflow commands, or a `cloud-url` that sends the job's OIDC token anywhere but `arkwarden.io` or a subdomain.
- **`--prose key|managed` network calls.** A call to anything but `api.anthropic.com` (`key`) or the `ARKWARDEN_PROXY_URL` proxy (`managed`), or with `--prose none` any network call at all or any telemetry. A call that carries more than the runbook text (steps, addresses, commands) it is meant to carry, such as Terraform attribute values or a secret. A credential (`ANTHROPIC_API_KEY`, `ARKWARDEN_PROXY_TOKEN`, the OIDC token) written to the output, a log, an error message or the manifest.
- **Release signing.** The release artifacts: a checksums file or archive whose cosign signature, SHA-256 checksum or build provenance attestation is missing or wrong, a signature that verifies for an identity other than this repository's `release.yml` at the release tag, or an Action install that accepts an archive it should have rejected.
- **Generated shell commands run by operators.** A runbook or control document that contains a command which, copied and run as written, does more than it says: a command built from an unquoted or unescaped value taken from the repository (an address, a name or a file path), so that one crafted resource name runs another command, or a destructive command presented without its warning.
- **Secrets and attribute values** reaching any generated document, the manifest or the logs. The exceptions are resource names, which can come from locals, module arguments or the variable defaults of a called local module, and module sources (without credentials) and versions.
- **Writing outside the output.** `generate` writing anything outside the `--out` directory, or `verify` writing anything at all.

Not in scope: vulnerabilities in Terraform, OpenTofu, the clouds or the model providers themselves (report those to their maintainers), a runbook step that is correct as written but whose effect the operator did not understand, and what someone does with the documents it writes.
