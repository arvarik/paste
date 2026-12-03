package main

import (
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arvarik/paste/internal/api"
	"github.com/arvarik/paste/internal/models"
	"github.com/arvarik/paste/internal/storage"
)

func setupServerTestEnv(t *testing.T) {
	t.Helper()
	originalDataDir := storage.DataDir
	originalLimits := storage.GetStorageLimits()
	storage.DataDir = t.TempDir()
	storage.GlobalCache.Lock()
	storage.GlobalCache.Items = make(map[string]models.CachedPaste)
	storage.GlobalCache.Unlock()
	storage.GlobalDiffCache.Lock()
	storage.GlobalDiffCache.Items = make(map[string]models.CachedDiff)
	storage.GlobalDiffCache.Unlock()

	t.Cleanup(func() {
		storage.DataDir = originalDataDir
		storage.SetStorageLimits(originalLimits)
		storage.GlobalCache.Lock()
		storage.GlobalCache.Items = make(map[string]models.CachedPaste)
		storage.GlobalCache.Unlock()
		storage.GlobalDiffCache.Lock()
		storage.GlobalDiffCache.Items = make(map[string]models.CachedDiff)
		storage.GlobalDiffCache.Unlock()
	})
}

func TestInjectOpenGraphTagsNormal(t *testing.T) {
	baseHTML := "<html><head><title>Paste</title>\n</head><body></body></html>"
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	future := now.Add(time.Hour)

	for _, id := range []string{"abc123", "0123456789abcdef0123456789abcdef"} {
		paste := models.CachedPaste{
			ID:        id,
			Title:     `Snippet "Demo"`,
			Preview:   "fmt.Println(\"ok\")",
			ExpiresAt: &future,
		}
		got := injectOpenGraphTags(baseHTML, paste, now)

		wantTitle := `<meta property="og:title" content="Snippet &#34;Demo&#34;">`
		wantDesc := `<meta property="og:description" content="fmt.Println(&#34;ok&#34;)">`
		wantImg := `<meta property="og:image" content="/api/pastes/` + id + `/preview.png">`
		wantCard := `<meta name="twitter:card" content="summary_large_image">`
		for _, want := range []string{wantTitle, wantDesc, wantImg, wantCard} {
			if !strings.Contains(got, want) {
				t.Fatalf("injectOpenGraphTags(%q) missing %q in:\n%s", id, want, got)
			}
		}
		if strings.Count(got, "</head>") != 1 {
			t.Fatalf("expected single </head>, got:\n%s", got)
		}
	}
}

func TestInjectOpenGraphTagsEscapesXSSPayloads(t *testing.T) {
	baseHTML := "<html><head><title>Paste</title>\n</head><body></body></html>"
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	payloads := []string{
		`abc"><script>alert(1)</script>&foo/bar`,
		`x"y<z>w&v/u`,
		`" onmouseover="alert(1)`,
		`a<b>c&d/e'f`,
	}

	for _, payload := range payloads {
		paste := models.CachedPaste{
			ID:      payload,
			Title:   payload + `</head><script>alert(2)</script>`,
			Preview: payload + `<img src=x onerror="alert(3)">`,
		}
		got := injectOpenGraphTags(baseHTML, paste, now)

		expectedSafeID := html.EscapeString(url.PathEscape(payload))
		wantTitle := `<meta property="og:title" content="` + html.EscapeString(paste.Title) + `">`
		wantDesc := `<meta property="og:description" content="` + html.EscapeString(paste.Preview) + `">`
		wantImg := `<meta property="og:image" content="/api/pastes/` + expectedSafeID + `/preview.png">`
		for _, want := range []string{wantTitle, wantDesc, wantImg} {
			if !strings.Contains(got, want) {
				t.Fatalf("payload %q: expected %q in:\n%s", payload, want, got)
			}
		}
		for _, forbidden := range []string{"<script", "</script>", "<img", `" onmouseover=`, `onerror="`} {
			if strings.Contains(got, forbidden) {
				t.Fatalf("payload %q leaked unescaped %q in:\n%s", payload, forbidden, got)
			}
		}
		// Injecting the 4 meta tags must add exactly 4 '<', 4 '>', and 16 '"' delimiters.
		if strings.Count(got, "<") != strings.Count(baseHTML, "<")+4 {
			t.Fatalf("payload %q injected extra '<' delimiters:\n%s", payload, got)
		}
		if strings.Count(got, ">") != strings.Count(baseHTML, ">")+4 {
			t.Fatalf("payload %q injected extra '>' delimiters:\n%s", payload, got)
		}
		if strings.Count(got, `"`) != strings.Count(baseHTML, `"`)+16 {
			t.Fatalf("payload %q injected extra '\"' delimiters:\n%s", payload, got)
		}
		if strings.Count(got, "</head>") != 1 {
			t.Fatalf("payload %q produced multiple </head> tags:\n%s", payload, got)
		}

		// Verify og:image attribute value contains no unescaped ", <, >, ', raw &, or extra / segments.
		prefix := `<meta property="og:image" content="`
		start := strings.Index(got, prefix)
		if start == -1 {
			t.Fatalf("missing og:image prefix in:\n%s", got)
		}
		rest := got[start+len(prefix):]
		end := strings.IndexByte(rest, '"')
		if end == -1 {
			t.Fatalf("unterminated og:image content attribute in:\n%s", got)
		}
		imgURL := rest[:end]
		if strings.ContainsAny(imgURL, "<>\"'") {
			t.Fatalf("og:image URL %q contains unescaped HTML characters", imgURL)
		}
		// Any '&' in the URL must be an HTML entity (e.g. "&amp;"), never a bare '&'.
		strippedEntities := strings.ReplaceAll(imgURL, "&amp;", "")
		if strings.Contains(strippedEntities, "&") {
			t.Fatalf("og:image URL %q contains unescaped '&'", imgURL)
		}
		if strings.Count(imgURL, "/") != 4 {
			t.Fatalf("og:image URL %q has unexpected slash count (%d != 4)", imgURL, strings.Count(imgURL, "/"))
		}
	}
}

func TestInjectOpenGraphTagsSkipsIneligiblePastes(t *testing.T) {
	baseHTML := "<html><head><title>Paste</title>\n</head><body></body></html>"
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Minute)

	cases := []struct {
		name  string
		paste models.CachedPaste
	}{
		{
			name:  "empty ID",
			paste: models.CachedPaste{Title: "NoID", Preview: "body"},
		},
		{
			name:  "burn after read",
			paste: models.CachedPaste{ID: "abc123", Title: "Secret", Preview: "secret", BurnAfterRead: true},
		},
		{
			name:  "expired at boundary",
			paste: models.CachedPaste{ID: "abc123", Title: "Old", Preview: "old", ExpiresAt: &now},
		},
		{
			name:  "expired in past",
			paste: models.CachedPaste{ID: "abc123", Title: "Old", Preview: "old", ExpiresAt: &past},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := injectOpenGraphTags(baseHTML, tc.paste, now)
			if got != baseHTML {
				t.Fatalf("expected unchanged HTML for %s, got:\n%s", tc.name, got)
			}
		})
	}
}

func TestFrontendHandlerOpenGraphAndXSSNonLeakage(t *testing.T) {
	setupServerTestEnv(t)

	templates, err := loadTemplates(filepath.Join("..", "..", "templates"))
	if err != nil {
		t.Fatalf("loadTemplates: %v", err)
	}

	id, _, err := storage.CreatePasteWithOptions(
		`Hello "XSS" <tag> & /dir`,
		`<script>alert("body")</script>`,
		"text",
		storage.CreateOptions{},
	)
	if err != nil {
		t.Fatalf("CreatePasteWithOptions: %v", err)
	}

	// Simulate an unexpected polluted key in cache to verify IsValidID blocks lookup too.
	maliciousKey := `bad"><script>alert(9)</script>&/`
	storage.GlobalCache.Lock()
	storage.GlobalCache.Items[maliciousKey] = models.CachedPaste{
		ID:      maliciousKey,
		Title:   "ShouldNeverRender",
		Preview: "ShouldNeverRender",
	}
	storage.GlobalCache.Unlock()

	mux := newServerMux(templates, filepath.Join("..", "..", "static", "dist"), "test-version")
	mwConfig := api.DefaultHTTPMiddlewareConfig()
	mwConfig.AccessLog.Writer = io.Discard
	middleware, err := api.NewHTTPMiddleware(mwConfig)
	if err != nil {
		t.Fatalf("NewHTTPMiddleware: %v", err)
	}
	defer middleware.Close()
	handler := middleware.WrapWithAuthentication(mux, api.APIAuthenticationMiddleware)

	t.Run("valid paste injects escaped OpenGraph tags", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/paste/"+id, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
			t.Fatalf("Content-Type = %q", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `<meta property="og:image" content="/api/pastes/`+id+`/preview.png">`) {
			t.Fatalf("missing canonical og:image in response")
		}
		if !strings.Contains(body, `<meta property="og:description" content="&lt;script&gt;alert(&#34;body&#34;)&lt;/script&gt;">`) {
			t.Fatalf("expected escaped og:description in response")
		}
		if strings.Contains(body, `<script>alert("body")</script>`) {
			t.Fatalf("raw script tag leaked in response")
		}
	})

	t.Run("XSS paths do not reflect into HTML", func(t *testing.T) {
		paths := []string{
			`/paste/abc"><script>alert(1)</script>&/`,
			`/paste/` + url.PathEscape(maliciousKey),
			`/paste/abc%22%3Cscript%3Ealert(1)%3C%2Fscript%3E%26%2F`,
			`/paste/new`,
			`/paste/unknown123`,
		}
		for _, target := range paths {
			req := httptest.NewRequest(http.MethodGet, target, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", target, rec.Code)
			}
			body := rec.Body.String()
			for _, forbidden := range []string{`property="og:image"`, `<script>alert`, `ShouldNeverRender`} {
				if strings.Contains(body, forbidden) {
					t.Fatalf("GET %s leaked %q in body", target, forbidden)
				}
			}
		}
	})

	t.Run("root diff healthz and 404 routes", func(t *testing.T) {
		for _, path := range []string{"/", "/diff/new"} {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d", path, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), `data-version="test-version"`) {
				t.Fatalf("GET %s missing template version", path)
			}
		}

		healthRec := httptest.NewRecorder()
		handler.ServeHTTP(healthRec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if healthRec.Code != http.StatusOK || healthRec.Body.String() != "ok\n" {
			t.Fatalf("GET /healthz = %d %q", healthRec.Code, healthRec.Body.String())
		}

		notFoundRec := httptest.NewRecorder()
		handler.ServeHTTP(notFoundRec, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))
		if notFoundRec.Code != http.StatusNotFound {
			t.Fatalf("GET /does-not-exist = %d, want 404", notFoundRec.Code)
		}
	})
}
