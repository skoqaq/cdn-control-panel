# Security policy

## Supported versions

Security fixes apply to the latest state of the default branch (`main`) and the newest published release (if applicable).

## Report a vulnerability

**Do not** report security vulnerabilities through public GitHub issues.

Report vulnerabilities privately through either of the following channels:

1. **[GitHub Security Advisories](https://github.com/skoqaq/cdn-control-panel/security/advisories/new)** (preferred)
2. Email `security-notice@corp.sko.pm`

Include a description of the issue, reproduction steps, and affected versions or configurations. You receive an initial acknowledgment within 72 hours.

## Security best practices

- Replace default credentials in `config.json` and the placeholder `textToken` in `static/config.yaml` before deploying.
- Set a strong random `CDN_SESSION_SECRET` environment variable and avoid committing TLS private keys (`*.key`).
- Deploy behind HTTPS and restrict admin panel access to trusted networks.
