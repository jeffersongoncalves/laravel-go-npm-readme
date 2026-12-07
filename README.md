![Laravel Go NPM Readme](banners/laravel-go-npm-readme.png)

# Laravel Go NPM Readme

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-npm-readme?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-npm-readme/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-npm-readme/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-npm-readme/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-npm-readme?style=flat-square)](LICENSE.md)

Fetch an npm package README from the registry and render it to HTML in [Laravel for Go](https://go.laravel.com). READMEs are cached per package, missing ones too; registry outages are not cached.

Go port of [jeffersongoncalves/laravel-npm-readme](https://github.com/jeffersongoncalves/laravel-npm-readme). Markdown renders with [goldmark](https://github.com/yuin/goldmark) (GFM + footnotes).

> The returned HTML is **untrusted** (a third-party README). Raw HTML is dropped and unsafe link schemes are blanked, but sanitize it before display anyway.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## How it differs from the PHP package

- The cache is per process, in memory (PHP uses the cache store).
- `FetchHTML` returns `(html, ok, err)`: `ok` is false for a URL that isn't an npmjs.com package page, or a package without a README; `err` is set when the registry is unreachable or answers 5xx (PHP returns `null`).
- No heading permalinks and no custom renderer hook.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-npm-readme
```

```go
import npmreadme "github.com/jeffersongoncalves/laravel-go-npm-readme"

laravel.Options{
	Packages: []laravel.Package{npmreadme.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `NPM_README_CACHE_MINUTES` | `60` | Minutes a README (or its absence) is cached |
| `NPM_README_REGISTRY_URL` | `https://registry.npmjs.org` | Registry base URL |
| `NPM_README_USER_AGENT` | `laravel-npm-readme` | User-Agent sent to the registry |
| `NPM_README_TIMEOUT` | `8` | Request timeout, seconds |

## Usage

```go
html, ok, err := npmreadme.From(r).FetchHTML(r, "https://www.npmjs.com/package/@acme/ui")
```

`PackageFromURL` (`name` or `@scope/name`, npmjs.com URLs only) and `RenderMarkdown` are exported too.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
