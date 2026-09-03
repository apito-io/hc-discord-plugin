# Contributing to Discord Notifications

1. Fork this repository.
2. `go test ./...`
3. Open a PR against `main`.
4. Releases: tag `vX.Y.Z`. GitHub Actions builds linux/darwin/windows × amd64/arm64, zips binary + `config.yml`, and publishes checksums.

To list this plugin in the public catalog, open a registry PR against [apito-io/plugins](https://github.com/apito-io/plugins) after the GitHub Release exists. Engine never clones or compiles this source.
