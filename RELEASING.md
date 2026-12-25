# Releasing

Release [AllRouter](https://github.com/Lore-Hex/AllRouter) first, then take that version here:

```bash
go get github.com/Lore-Hex/AllRouter@v0.1.0 && go mod tidy
go test ./...
```

Merge that, then tag the same version:

```bash
git tag -a v0.1.0 -m "v0.1.0"
git push origin v0.1.0
```

GitHub Actions builds for macOS, Linux and Windows, and publishes the GitHub release with checksums.
