# soundcloud-go

[![ci](https://github.com/mechanical-collective/soundcloud-go/actions/workflows/ci.yml/badge.svg)](https://github.com/mechanical-collective/soundcloud-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/mechanical-collective/soundcloud-go.svg)](https://pkg.go.dev/github.com/mechanical-collective/soundcloud-go)

A Go client for the [SoundCloud public API](https://developers.soundcloud.com/docs/api/guide),
shaped like Kubernetes' `client-go`: typed API objects, a versioned clientset,
and an in-memory fake for tests.

**Documentation: <https://mechanical-collective.github.io/soundcloud-go/>**

```bash
go get github.com/mechanical-collective/soundcloud-go@latest
```

```go
import (
	"github.com/mechanical-collective/soundcloud-go/pkg/client/auth"
	clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
)

token, err := auth.Login(clientID, clientSecret) // interactive; see the docs for other flows
client, err := clientset.NewForConfig(token, clientID)

me, err := client.SoundcloudV1().Me().Get(ctx)
tracks, err := client.SoundcloudV1().Tracks().Search(ctx, "dub techno", 20)
```

- [Quickstart](https://mechanical-collective.github.io/soundcloud-go/quickstart)
- [Reference](https://mechanical-collective.github.io/soundcloud-go/reference/clientset)
- [Examples](https://mechanical-collective.github.io/soundcloud-go/examples/upload-a-track): complete
  programs in [`examples/`](examples), compiled by CI.

## Versioning

[Semantic Versioning](https://semver.org), released by
[release-please](https://github.com/googleapis/release-please) from
[Conventional Commits](https://www.conventionalcommits.org). The module is
pre-1.0: patch releases never break the API, but minor releases may. Each
break is called out in the [changelog](CHANGELOG.md). Details:
[Versioning](https://mechanical-collective.github.io/soundcloud-go/versioning).

## Contributing

The dev environment is a Nix flake with direnv, and `task check` runs
everything CI runs. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE). Not affiliated with or endorsed by SoundCloud; use of the API is
subject to [SoundCloud's API terms](https://developers.soundcloud.com/docs/api/terms-of-use).
