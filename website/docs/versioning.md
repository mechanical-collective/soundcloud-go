---
sidebar_position: 4
title: Versioning
---

# Versioning

soundcloud-go follows [Semantic Versioning](https://semver.org). Releases are
git tags of the form `vMAJOR.MINOR.PATCH`, which is what the Go module proxy
and `go get` resolve.

```bash
go get github.com/mechanical-collective/soundcloud-go@v0.1.0   # a specific release
go get github.com/mechanical-collective/soundcloud-go@latest   # newest release
```

## Before 1.0

The module is in `v0`. While it is:

- **patch** releases (`v0.1.0` → `v0.1.1`) only fix bugs. They never change the API.
- **minor** releases (`v0.1.x` → `v0.2.0`) add features and **may** contain
  breaking changes. Each breaking change is listed under ⚠ BREAKING CHANGES in
  the [changelog](https://github.com/mechanical-collective/soundcloud-go/blob/main/CHANGELOG.md).

So `go get -u=patch` is always safe, and a minor bump is worth reading the
changelog for. From `v1.0.0`, breaking changes require a new major version
and a `/v2` module path, as Go requires.

## How releases are made

Releases are automated with
[release-please](https://github.com/googleapis/release-please) from
[Conventional Commits](https://www.conventionalcommits.org) on `main`:

| Commit | Effect on the next release |
|---|---|
| `fix: ...` | patch |
| `feat: ...` | minor |
| `feat!: ...`, or a `BREAKING CHANGE:` footer | minor while in `v0`, major from `v1` |
| `docs:`, `test:`, `chore:`, `ci:`, `refactor:` | no release |

release-please keeps a **release PR** open that collects the changelog and
the next version number. Merging it tags the release and publishes it on
GitHub. Nothing needs to be published by hand: the Go module proxy picks up
the tag the first time someone requests that version.

## What counts as the API

Everything exported from `pkg/...`: function signatures, struct fields, the
typed client interfaces, and the fake clientset's exported `Data` fields.

Adding a method to a typed client interface (say `TrackInterface`) **is** a
breaking change for anyone who implements that interface, but not for anyone
who only calls it. The changelog flags such changes, because the fake
clientset and any hand-written mocks have to follow.
