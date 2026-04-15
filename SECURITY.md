# Security Policy

## Supported Versions

We prioritize handling security issues for the main branch and the most recent release. We do not commit to providing patches or backports for older, unmaintained versions.

## Reporting a Security Issue

Please do not disclose security vulnerabilities in public Issues.

Follow these steps to report:

1. Prefer using GitHub Private Vulnerability Reporting:
   `https://github.com/sohu-mptc/dpilot/security/advisories/new`
2. If this feature is not enabled for the repository, contact the project maintainers directly and avoid disclosing vulnerability details in public channels.

Please include the following in your report:

- Vulnerability type and scope of impact
- Affected versions or branches
- Steps to reproduce
- Possible exploitation conditions
- Suggested fix or mitigation

## Handling Process

Upon receiving a report, maintainers will promptly:

- Confirm and triage the issue
- Reproduce and assess the impact
- Develop and verify a fix
- Publish a fix advisory

If you would like to be publicly acknowledged, we will credit you in the security fix advisory.

## Security Best Practices for Users

- Do not use default passwords in production environments
- Set a strong `JWT_SECRET` specifically for production
- Minimize database account privileges
- Use HTTPS when exposing the Web Portal and API
- Inject sensitive configuration through environment variables or a secure secrets management system
- Regularly update dependencies and deployment versions

## Disclosure Policy

Please avoid publicly discussing reproducible vulnerability details before a patch is released to minimize risk to users.
