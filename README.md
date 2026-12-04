# imprint

```
    _                      _       __
   (_)___ ___  ____  _____(_)___  / /_
  / / __ `__ \/ __ \/ ___/ / __ \/ __/
 / / / / / / / /_/ / /  / / / / / /_
/_/_/ /_/ /_/ .___/_/  /_/_/ /_/\__/
           /_/

                   github.com/fecailabs
```

A fast, concurrent web technology detector. imprint fingerprints the stack behind a web
application — servers, CDNs, WAFs, languages, frameworks, CMS platforms, JavaScript
libraries and analytics — from a single request per target, with no browser and no
external services. Written in Go, it ships as one static binary with an embedded catalog
of more than 7,700 technologies across 108 categories.

## Why

Technology detection is the first step of any web assessment: every later tool (scanner,
fuzzer, exploit) depends on knowing what is actually running. imprint does that one job
quickly and accurately, and emits structured output that the rest of a toolkit can consume.

## Installation

Requires Go 1.23 or newer.

```bash
git clone https://github.com/fecailabs/imprint
cd imprint
go build -o imprint .
```

Or install directly:

```bash
go install github.com/fecailabs/imprint@latest
```

## Usage

Detect the stack of a single target:

```bash
imprint example.com
```

Several targets at once:

```bash
imprint example.com shop.example.com api.example.com
```

From a file or a pipe:

```bash
cat hosts.txt | imprint
```

JSON output for scripting:

```bash
imprint example.com -json -o result.json
```

Probe extra paths and merge the technologies, with your own fingerprints:

```bash
imprint example.com --paths /admin,/wp-login.php --rules extra.json
```

Tune concurrency and timeout:

```bash
imprint -c 100 -t 8 example.com
```

## Options

| Option | Description |
|--------|-------------|
| `TARGET...` | One or more targets (host or URL); also read from standard input |
| `-c <N>` | Concurrent requests (default: 40) |
| `-t <SECS>` | Per-request timeout in seconds (default: 10) |
| `--retries <N>` | Retries per request on network error (default: 2) |
| `-k` | Skip TLS certificate verification (verification is on by default) |
| `--paths <LIST>` | Extra comma-separated paths to probe and merge (e.g. `/admin,/.well-known/security.txt`) |
| `--rules <FILE>` | Additional technology fingerprints file (Wappalyzer JSON) |
| `--crawl` | Follow same-host links from the first response and merge their technologies |
| `-json` | Write results as JSON |
| `-o <FILE>` | Write output to a file |
| `-nc` | Disable coloured output |
| `-q` | Suppress the banner |
| `-version` | Print the version and exit |

## Output

Terminal output lists, per target, the resolved URL, status, IP, server and page title,
followed by each detected technology with its version (when exposed) and categories.

JSON output is an array of result objects:

```json
[
  {
    "target": "example.com",
    "url": "https://example.com/",
    "status": 200,
    "ip": "93.184.216.34",
    "server": "nginx",
    "technologies": [
      { "name": "Nginx", "version": "1.25.3", "categories": ["Web server"], "confidence": 100 }
    ]
  }
]
```

## Fingerprints

The catalog in `data/technologies.json` uses a Wappalyzer-compatible schema: regular
expressions over headers, cookies, meta tags, HTML, inline and external scripts and URLs,
with `implies` / `requires` / `excludes` relationships and `\;version:\1` version
extraction. It is embedded into the binary. Surfaces that require a browser (`js`, `dom`,
`css`) are not evaluated, which is why a small number of browser-only technologies are not
detected from a single request.

The bundled dataset is derived from the Wappalyzer technology definitions, obtained from
[projectdiscovery/wappalyzergo](https://github.com/projectdiscovery/wappalyzergo) under the
MIT License; see [`NOTICE`](NOTICE). Refreshing or extending it is described in
[`CONTRIBUTING.md`](CONTRIBUTING.md).

## Legal notice

imprint is intended for authorised security testing, bug bounty programs and educational
use only. Do not run it against systems you do not own or do not have explicit written
permission to test. Unauthorised scanning may be illegal in your jurisdiction. The authors
accept no liability for misuse.

## License

MIT. See [LICENSE](LICENSE).
