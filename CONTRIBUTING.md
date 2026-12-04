# Contributing

Contributions are welcome. Please open an issue to discuss significant changes before
sending a pull request.

## Development

```bash
go build ./...
go test ./...
go vet ./...
gofmt -l .
```

`gofmt -l .` must print nothing and `go vet ./...` must pass before a pull request.

## Fingerprints

imprint's fingerprint database is its own original work, embedded in
`internal/techdb/data.go` as two JSON constants: `categoriesJSON` (`{id: name}`) and
`technologiesJSON` (keyed by technology name). Each technology uses these schema fields:
`cats`, `headers`, `cookies`, `meta`, `html`, `scriptSrc`, `scripts`, `url`, `implies`,
`requires`, `excludes`, `website`, `cpe`. Patterns are regular expressions (RE2) with an
optional `\;version:\1` suffix that extracts a version from a capture group.

To add or change a technology, edit those constants and keep patterns specific enough not
to match a bare page (a test guards against false positives). Prefer a distinctive signal —
a `Server` header, a cookie name, a `meta generator`, a script source or a unique HTML
marker. Run `go test ./...` and verify live against a couple of real sites. Users can also
supply extra rules at runtime with `--rules <FILE>` using the same schema.

Add a test for any new matching or version-extraction behaviour.

## Scope

imprint is for authorised security testing and research. Do not submit features whose
only purpose is unauthorised access, and keep testing limited to assets you may assess.
