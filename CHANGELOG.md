# Changelog

All notable changes to this project are documented in this file. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Inline-script matching surface (`scripts`), complementing external script sources.
- Expanded the embedded catalog to more than 7,700 technologies across 108 categories,
  derived from the Wappalyzer definitions distributed by projectdiscovery/wappalyzergo
  (MIT); see `NOTICE`.
- CPE identifiers in the output for detected technologies that carry one, enabling
  downstream vulnerability matching.

### Fixed
- Rewrote the eight catalog patterns that used lookahead, lookbehind or a malformed
  version separator into equivalents the RE2 engine accepts, so every pattern now
  compiles.

## [0.1.0]

### Added
- Concurrent web technology detection over HTTP and HTTPS.
- Wappalyzer-compatible fingerprint engine: regular-expression matching across response
  headers, cookies, meta tags, HTML, script sources and URLs, with `implies`, `requires`
  and `excludes` resolution and `\;version:\1` version extraction.
- Embedded, self-contained technology catalog covering web servers, CDNs, WAFs,
  languages, frameworks, CMS platforms, JavaScript libraries and analytics.
- Coloured terminal output and structured JSON output.
- Target input from arguments or standard input, with configurable concurrency and
  per-request timeout.
