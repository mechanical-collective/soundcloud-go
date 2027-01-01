# Contributing

## Development environment

The toolchain (Go, golangci-lint, Task, Node) is pinned by `flake.nix` /
`flake.lock`, and CI uses the same shell, so versions cannot drift between
your machine and CI.

With [Nix](https://nixos.org) and [direnv](https://direnv.net):

```bash
direnv allow      # once; the shell then loads whenever you cd in
```

Without direnv, `nix develop` drops you into the same shell. Without Nix,
install the tools listed in `flake.nix` yourself; the versions in CI are the
ones in `flake.lock`.

To run the examples against the real API, copy `.env.example` to `.env` and
fill it in. direnv loads it, and it's gitignored.

## Tasks

```bash
task              # list everything
task check        # everything CI checks: run before pushing
task test         # unit tests; task test -- -run TestFoo ./pkg/client/auth
task test:race    # with the race detector
task lint         # golangci-lint
task fmt          # gofmt -w
task docs:start   # docs with live reload on http://localhost:3000/soundcloud-go/
task example -- search -q techno
```

CI runs `task ci:go`, `task lint` and `task ci:docs` inside `nix develop .#ci`.
Add a new check as a task, then call it from the workflow. Never write the
command in the workflow directly.

## Commit messages

Releases are cut automatically from commit messages on `main`, so they follow
[Conventional Commits](https://www.conventionalcommits.org):

| Prefix | Use for | Release |
|---|---|---|
| `fix:` | a bug fix | patch |
| `feat:` | new API or behaviour | minor |
| `feat!:` / `BREAKING CHANGE:` footer | anything that breaks a caller | minor before 1.0, major after |
| `docs:` `test:` `refactor:` `ci:` `chore:` | everything else | none |

Say what broke and how to migrate in the `BREAKING CHANGE:` footer. It goes
straight into the changelog.

## Adding to the API

- Adding a method to a typed client interface (`TrackInterface` and friends)
  means adding it to the fake in `pkg/client/clientset/versioned/typed/soundcloud/v1/fake`
  too. It's a breaking change for anyone implementing the interface, so mark it `feat!:`.
- Document the behaviour in `website/docs/reference/`, and note any case where
  SoundCloud's behaviour differs from its docs. Most of the reference exists
  for exactly those cases.
- Errors must never include a token endpoint response body. See `auth.TokenError`.

## Examples

Each directory in `examples/` is a real program. The docs embed its source
directly, and CI builds it, so an example that stops compiling fails CI
rather than misleading a reader.
