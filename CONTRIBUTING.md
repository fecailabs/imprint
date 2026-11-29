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

The technology catalog lives in `data/technologies.json` and `data/categories.json`,
using a Wappalyzer-compatible pattern schema (regular expressions over headers, cookies,
meta tags, HTML, inline and external scripts and URLs, with `implies`, `requires` and
`excludes` relationships and `\;version:\1` version extraction).

The catalog is derived from the Wappalyzer definitions distributed by
[projectdiscovery/wappalyzergo](https://github.com/projectdiscovery/wappalyzergo) (MIT).
To refresh it from upstream, fetch that project's `fingerprints_data.json` and
`categories_data.json`, keep the schema fields imprint evaluates
(`cats`, `headers`, `cookies`, `meta`, `html`, `scriptSrc`, `scripts`, `url`, `implies`,
`requires`, `excludes`, `website`, `cpe`), and map categories to `{id: name}`.

After editing the JSON, regenerate the embedded copy so the binary stays self-contained:

```bash
{
  printf 'package techdb\n\nconst categoriesJSON = `'; cat data/categories.json
  printf '`\n\nconst technologiesJSON = `'; cat data/technologies.json
  printf '`\n'
} > internal/techdb/data.go
gofmt -w internal/techdb/data.go
```

Add a test for any new matching or version-extraction behaviour.

## Scope

imprint is for authorised security testing and research. Do not submit features whose
only purpose is unauthorised access, and keep testing limited to assets you may assess.
