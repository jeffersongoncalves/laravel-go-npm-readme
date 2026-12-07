package npmreadme_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	nr "github.com/jeffersongoncalves/laravel-go-npm-readme"
)

func TestPackageURLs(t *testing.T) {
	cases := []struct {
		url, want string
		ok        bool
	}{
		{"https://www.npmjs.com/package/@acme/ui?activeTab=readme", "@acme/ui", true},
		{"npmjs.com/package/left-pad", "left-pad", true},
		{"https://evil.com/npmjs.com/package/x", "", false},
		{"https://www.npmjs.com/search?q=x", "", false},
	}
	for _, c := range cases {
		if got, ok := nr.PackageFromURL(c.url); got != c.want || ok != c.ok {
			t.Errorf("PackageFromURL(%q) = %q, %v", c.url, got, ok)
		}
	}
}

func TestMarkdownDropsRawHTML(t *testing.T) {
	if html := nr.RenderMarkdown("# A\n\n<script>x</script>"); !strings.Contains(html, "<h1>A</h1>") || strings.Contains(html, "<script>") {
		t.Errorf("RenderMarkdown = %q", html)
	}
}

func TestFetchesAndCachesIncludingMissing(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{nr.New()}})
	fake := httpclienttest.New(client).
		Respond("https://registry.npmjs.org/@acme%2Fui", httpclienttest.JSON(map[string]string{"readme": "# UI"})).
		Respond("https://registry.npmjs.org/empty", httpclienttest.JSON(map[string]string{"readme": "ERROR: No README data found!"})).
		Respond("https://registry.npmjs.org/down", httpclienttest.Status(503))
	ctx := client.Context()
	npm := nr.From(ctx)

	for range 2 {
		html, ok, err := npm.FetchHTML(ctx, "https://www.npmjs.com/package/@acme/ui")
		if err != nil || !ok || !strings.Contains(html, "<h1>UI</h1>") {
			t.Fatalf("ui = %q, %v, %v", html, ok, err)
		}
	}
	for range 2 {
		if _, ok, err := npm.FetchHTML(ctx, "https://www.npmjs.com/package/empty"); ok || err != nil {
			t.Fatalf("empty = %v, %v", ok, err)
		}
	}
	for range 2 {
		if _, ok, err := npm.FetchHTML(ctx, "https://www.npmjs.com/package/down"); ok || err == nil {
			t.Fatalf("down = %v, %v", ok, err)
		}
	}

	fake.AssertSentCount(4) // ui + empty cached once each; the 503 is retried
	if !fake.Sent()[0].HasHeader("User-Agent", "laravel-npm-readme") {
		t.Errorf("headers = %+v", fake.Sent()[0])
	}
}
