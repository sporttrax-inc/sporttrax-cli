# Security policy

## Reporting a vulnerability

Please report security issues privately. Do **not** open a public GitHub
issue, and do not include credentials or tokens in your report.

- Email: **security@sporttrax.com**
- Or use GitHub's [private vulnerability reporting][pvr] on this
  repository (Security → Report a vulnerability).

[pvr]: https://docs.github.com/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability

Include what you did, what you expected, and what happened — a minimal
reproduction, the `sporttrax --version` output, and your OS/architecture
are usually enough. We aim to acknowledge reports within a few business
days.

## Scope

This policy covers the `sporttrax` CLI in this repository: the binary, its
handling of credentials and API responses, the release artifacts, and the
MCP server it exposes.

Vulnerabilities in the SportTrax API or web application itself are **out
of scope here** — report those to the same address, noting that they
concern the server rather than the CLI.

## What matters most in this CLI

If you are looking for somewhere to start, these are the areas where a bug
would hurt most:

- **Token handling.** Tokens are stored in the OS keychain, falling back
  to `hosts.json` (0600, written atomically) in the config directory. A
  host already using keychain storage is never silently downgraded to
  plaintext `hosts.json`, and keychain deletion errors on logout fail
  rather than reporting success. A token must only ever be sent to a host
  the user vouched for — a stock environment, one declared in
  `config.yaml`, or localhost — and must never be written to logs,
  including `--verbose` output. On Unix, world-writable `config.yaml`
  files are refused and relative `XDG_CONFIG_HOME` paths are ignored.
- **Transport.** API URLs must be `https`; plain `http` is accepted only
  for localhost. Cross-host redirects, scheme downgrades, and embedded
  credentials are refused, and disabling certificate verification is
  refused for the stock environments (including explicit ports and
  trailing-dot FQDNs).
- **Terminal and CSV output.** Server-supplied text (meet, athlete, team,
  and venue names are user-submitted, as are server error messages and
  headers) is sanitized of escape sequences, control characters, and
  Unicode bidirectional overrides before it reaches a terminal or stderr,
  and CSV formula triggers are neutralized. `--json` and the MCP tools
  are deliberately verbatim, since nothing interprets them as a terminal.
- **Release provenance.** Release archives and `checksums.txt` are built
  in CI with pinned toolchain/action revisions and published with GitHub
  SLSA build-provenance attestations (`gh attestation verify`).

## Supported versions

Fixes land on the latest release. There are no long-term support
branches — please upgrade before reporting.
