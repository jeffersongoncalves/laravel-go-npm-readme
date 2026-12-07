// Package npmreadme fetches an npm package README from the registry and renders it to HTML
// for Laravel for Go, cached per package (missing READMEs too; registry outages are not cached).
//
// The returned HTML is UNTRUSTED (a third-party README). Sanitize it before display.
package npmreadme

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

const noReadme = "ERROR: No README data found!"

// Config holds the package settings.
type Config struct {
	CacheFor    time.Duration // NPM_README_CACHE_MINUTES, default 60
	RegistryURL string        // NPM_README_REGISTRY_URL, default "https://registry.npmjs.org"
	UserAgent   string        // NPM_README_USER_AGENT, default "laravel-npm-readme"
	Timeout     time.Duration // NPM_README_TIMEOUT (seconds), default 8
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{CacheFor: time.Hour, RegistryURL: "https://registry.npmjs.org", UserAgent: "laravel-npm-readme", Timeout: 8 * time.Second}
}

type cached struct {
	html    string // "" = the package has no README
	fetched time.Time
}

// Readme is the README fetcher, with a per-process cache keyed by package.
type Readme struct {
	configure []func(cfg *Config)
	config    Config

	mu    sync.Mutex
	cache map[string]cached // ponytail: per-process memory cache, lost on restart; move to the cache store if that matters
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Readme {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Readme{configure: configure, config: cfg, cache: map[string]cached{}}
}

// WithConfig returns a fetcher with cfg as is, for use outside the framework's Register.
func WithConfig(cfg Config) *Readme { return &Readme{config: cfg, cache: map[string]cached{}} }

// Register reads NPM_README_* and binds the fetcher.
func (n *Readme) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.CacheFor = time.Duration(env.Int("NPM_README_CACHE_MINUTES", 60)) * time.Minute
	cfg.RegistryURL = env.String("NPM_README_REGISTRY_URL", cfg.RegistryURL)
	cfg.UserAgent = env.String("NPM_README_USER_AGENT", cfg.UserAgent)
	cfg.Timeout = time.Duration(env.Int("NPM_README_TIMEOUT", 8)) * time.Second
	for _, c := range n.configure {
		c(&cfg)
	}
	n.mu.Lock()
	n.config, n.cache = cfg, map[string]cached{}
	n.mu.Unlock()
	app.Services(n)
	return nil
}

// From resolves the registered fetcher.
func From(ctx context.Context) *Readme { return laravel.ServicesOf[*Readme](ctx) }

// FetchHTML returns the README HTML for an npmjs.com package URL. ok is false when the URL
// isn't a package page or the package has no README (cached). err is set when the registry
// is unreachable or answers 5xx (not cached, PHP returns null).
func (n *Readme) FetchHTML(ctx context.Context, npmURL string) (html string, ok bool, err error) {
	pkg, found := PackageFromURL(npmURL)
	if !found {
		return "", false, nil
	}
	n.mu.Lock()
	hit, cachedOK := n.cache[pkg]
	n.mu.Unlock()
	if cachedOK && time.Since(hit.fetched) < n.config.CacheFor {
		return hit.html, hit.html != "", nil
	}

	html, err = n.render(ctx, pkg)
	if err != nil {
		return "", false, err
	}
	n.mu.Lock()
	n.cache[pkg] = cached{html, time.Now()}
	n.mu.Unlock()
	return html, html != "", nil
}

// render returns the package's README as HTML, "" when it has none.
func (n *Readme) render(ctx context.Context, pkg string) (string, error) {
	u := strings.TrimRight(n.config.RegistryURL, "/") + "/" + strings.ReplaceAll(pkg, "/", "%2F")
	res, err := httpclient.BaseURL("").Header("User-Agent", n.config.UserAgent).AcceptJSON().
		Timeout(n.config.Timeout).Get(ctx, u)
	if err != nil {
		return "", err
	}
	if res.ClientError() {
		return "", nil
	}
	if !res.Successful() {
		return "", fmt.Errorf("npmreadme: the registry answered %d for %s", res.Status, pkg)
	}
	body, err := res.JSON[struct {
		Readme string `json:"readme"`
	}]()
	if err != nil {
		return "", nil
	}
	readme := strings.TrimSpace(body.Readme)
	if readme == "" || readme == noReadme {
		return "", nil
	}
	return RenderMarkdown(readme), nil
}

var (
	hostRE    = regexp.MustCompile(`(?i)^(?:https?://)?(?:www\.)?npmjs\.com(?:[/?#]|$)`)
	packageRE = regexp.MustCompile(`/package/(@[^/?#]+/[^/?#]+|[^/?#]+)`)
)

// PackageFromURL returns name or @scope/name from an npmjs.com package URL.
func PackageFromURL(u string) (string, bool) {
	u = strings.TrimSpace(u)
	if !hostRE.MatchString(u) {
		return "", false
	}
	m := packageRE.FindStringSubmatch(u)
	if m == nil {
		return "", false
	}
	return strings.TrimRight(m[1], "/"), true
}

var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote))

// RenderMarkdown renders GitHub-flavoured markdown to HTML. Raw HTML is dropped and unsafe
// link schemes are blanked.
func RenderMarkdown(md string) string {
	var buf bytes.Buffer
	if err := markdown.Convert([]byte(md), &buf); err != nil {
		return ""
	}
	return buf.String()
}
