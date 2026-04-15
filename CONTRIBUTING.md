# Contributing Guide

Thank you for your interest in DPILOT. We welcome contributions of all forms: code, documentation, tests, issue reports, and usage feedback.

## Before You Begin

Before submitting a contribution, please read the following documents:

- Code of Conduct: [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md)
- Security Policy: [`SECURITY.md`](SECURITY.md)
- Project Overview: [`README.md`](README.md)

## How You Can Contribute

- Report bugs
- Suggest new features
- Improve documentation
- Submit code fixes or new features
- Add tests and examples

## Reporting Issues

### Bugs

Please submit bugs via GitHub Issues:

`https://github.com/sohu-mptc/dpilot/issues`

Please include the following information:

- Problem description
- Steps to reproduce
- Expected behavior vs. actual behavior
- Runtime environment
- Logs, error messages, or screenshots

### Documentation Issues

If documentation is inaccurate, missing examples, or unclear, simply submit a documentation Issue or Pull Request.

### Security Issues

Do not disclose security vulnerabilities in public Issues. Please read [`SECURITY.md`](SECURITY.md) first.

## Local Development

### 1. Fork and Clone the Repository

```bash
git clone https://github.com/YOUR_USERNAME/dpilot.git
cd dpilot
```

### 2. Backend Development

```bash
cd server
make mod-download
make build
make test
```

### 3. Frontend Development

```bash
cd ../web
npm install
npm run build
```

### 4. Documentation Development

```bash
cd ../docs
npm install
npm run docs:build
```

## Branching and Commits

Use clear branch naming conventions, for example:

- `feature/xxx`
- `fix/xxx`
- `docs/xxx`

Commit messages should follow Conventional Commits:

- `feat:`
- `fix:`
- `docs:`
- `refactor:`
- `test:`
- `chore:`

## Pull Request Requirements

When submitting a PR, please ensure:

- Changes have a clear purpose
- Description explains the reason and scope of impact
- Necessary tests or verification steps are included
- Documentation stays consistent with code changes
- No unrelated formatting or large noisy changes are included

If changes involve UI, APIs, or job behavior, please attach screenshots, call examples, or compatibility notes.

## Documentation Contribution Guidelines

- User-facing documentation goes in `docs/docs/`
- Root `README.md` handles project overview, quick start, and entry navigation
- Module-level documentation goes in `server/README.md` and `web/README.md` respectively

## Conduct and Collaboration

- Respect existing architecture and code style
- Fix issues first, then do additional refactoring
- When changing external interfaces, configuration items, or documentation entry points, always update documentation accordingly

## License

By submitting contributions to this project, you agree that your contributions will be published under the Apache License 2.0. See [`LICENSE`](LICENSE) for details.
