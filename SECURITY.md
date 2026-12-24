# Security policy

Warden reads a Kubernetes cluster during incidents, so a flaw in it can widen what an
attacker in that cluster sees or does. Reports are welcome.

## Reporting a vulnerability

Report privately through GitHub: the repository's **Security** tab, then **Report a
vulnerability**. Please don't open a public issue or pull request for a security
problem.

Include what you can of:

- the version (`/health` returns it) or commit,
- the input that triggers it (an alert payload, a log line, a request),
- what Warden did and what it should have done.

You can expect an acknowledgement within 7 days and a fix or a decision within 30.
Warden is maintained by one person, so there is no bug bounty.

## Supported versions

Only the latest release gets fixes. Releases are cut weekly from `main`
([releases](https://github.com/Blacklotus89898/Warden/releases)); upgrade to the newest
before reporting if you can.

## What counts

The security promises are listed in the [threat model](docs/security/threat-model.md).
Breaking one of them is a vulnerability, in particular:

- any request to the Kubernetes API that is not a `GET` in the catalogue pinned by
  `boundary_test.go`, or any read of Secrets, ConfigMaps, exec, attach, proxy or
  port-forward;
- any GitHub call outside the fix catalogue, a merge, or a push to `main`;
- a secret from logs, events or alert labels that survives redaction into ntfy, the
  console or the API;
- signing in to the console without a valid identity token, or a console write
  without the CSRF header;
- a way for an alert, log or event to change what Warden collects beyond its own
  namespace's read-only evidence.

Known, accepted limits (also in the threat model) are not vulnerabilities: regex
redaction misses secrets it has no pattern for, and the alert webhook trusts whoever
can reach it on the network.
