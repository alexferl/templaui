package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoutesRender(t *testing.T) {
	titles := map[string]string{
		"/":                "<title>Introduction | TemplaUI</title>",
		"/getting-started": "<title>Getting started | TemplaUI</title>",
		"/theming":         "<title>Theming | TemplaUI</title>",
		"/interactivity":   "<title>Interactivity | TemplaUI</title>",
		"/accessibility":   "<title>Accessibility | TemplaUI</title>",
		"/elements":        "<title>Elements | TemplaUI</title>",
		"/components":      "<title>Components | TemplaUI</title>",
		"/form":            "<title>Form | TemplaUI</title>",
		"/layout":          "<title>Layout | TemplaUI</title>",
		"/grid":            "<title>Columns &amp; grid | TemplaUI</title>",
		"/helpers":         "<title>Helpers | TemplaUI</title>",
	}

	pages := routes()
	if len(pages) != len(titles) {
		t.Fatalf("routes() returned %d pages, want %d", len(pages), len(titles))
	}

	for path, title := range titles {
		page, ok := pages[path]
		if !ok {
			t.Errorf("route %q is missing", path)
			continue
		}

		var buf bytes.Buffer
		if err := page.Render(context.Background(), &buf); err != nil {
			t.Errorf("render %q: %v", path, err)
			continue
		}

		html := buf.String()
		if !strings.HasPrefix(html, "<!doctype html>") {
			t.Errorf("%q does not start with a doctype", path)
		}
		if !strings.Contains(html, title) {
			t.Errorf("%q is missing %q", path, title)
		}
	}
}

func TestWriteStatic(t *testing.T) {
	dir := t.TempDir()
	pages := routes()
	if err := writeStatic(dir, pages); err != nil {
		t.Fatalf("writeStatic: %v", err)
	}

	for path := range pages {
		rel := strings.TrimPrefix(path, "/")
		name := filepath.Join(dir, filepath.FromSlash(rel), "index.html")
		if rel == "" {
			name = filepath.Join(dir, "index.html")
		}

		info, err := os.Stat(name)
		if err != nil {
			t.Errorf("%q: %v", path, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("%q: wrote an empty file", path)
		}
	}
}

func TestBasePath(t *testing.T) {
	for in, want := range map[string]string{
		"":            "",
		"/":           "",
		"templaui":    "/templaui",
		"/templaui/":  "/templaui",
		" /templaui ": "/templaui",
	} {
		if got := normalizeBase(in); got != want {
			t.Errorf("normalizeBase(%q) = %q, want %q", in, got, want)
		}
	}

	old := basePath
	t.Cleanup(func() { basePath = old })
	basePath = "/templaui"

	var buf bytes.Buffer
	if err := HomePage().Render(context.Background(), &buf); err != nil {
		t.Fatalf("render home: %v", err)
	}

	html := buf.String()
	for _, want := range []string{
		`href="/templaui/"`,
		`href="/templaui/getting-started"`,
		`href="/templaui/elements"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("home page is missing %q", want)
		}
	}
}
