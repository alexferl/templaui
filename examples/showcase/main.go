// Command showcase is TemplaUI's documentation and live-example site.
//
// Run it with:
//
//	go run ./examples/showcase
//
// or write a static HTML version with:
//
//	go run ./examples/showcase -out dist
//
// Project GitHub Pages sites live under a subpath; prefix internal links
// with -base when exporting:
//
//	go run ./examples/showcase -base /templaui -out dist
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/a-h/templ"
)

func routes() map[string]templ.Component {
	return map[string]templ.Component{
		"/":                HomePage(),
		"/getting-started": GettingStartedPage(),
		"/theming":         ThemingPage(),
		"/interactivity":   InteractivityPage(),
		"/accessibility":   AccessibilityPage(),
		"/elements":        ElementsPage(),
		"/components":      ComponentsPage(),
		"/form":            FormPage(),
		"/layout":          LayoutPage(),
		"/grid":            GridPage(),
		"/helpers":         HelpersPage(),
	}
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	out := flag.String("out", "", "write static HTML to this directory instead of serving")
	base := flag.String("base", "", "base path for internal links, for example /templaui")
	flag.Parse()

	basePath = normalizeBase(*base)
	pages := routes()
	if *out != "" {
		if err := writeStatic(*out, pages); err != nil {
			log.Fatal(err)
		}
		log.Printf("wrote %d pages to %s", len(pages), *out)
		return
	}

	mux := http.NewServeMux()
	for path, page := range pages {
		mux.Handle("GET "+path, templ.Handler(page))
	}

	displayAddr := *addr
	if strings.HasPrefix(displayAddr, ":") {
		displayAddr = "localhost" + displayAddr
	}
	log.Printf("TemplaUI showcase listening on http://%s", displayAddr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

// writeStatic renders each page to <dir>/<path>/index.html.
func writeStatic(dir string, pages map[string]templ.Component) error {
	for path, page := range pages {
		rel := strings.TrimPrefix(path, "/")
		file := filepath.Join(dir, filepath.FromSlash(rel), "index.html")
		if rel == "" {
			file = filepath.Join(dir, "index.html")
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", filepath.Dir(file), err)
		}
		f, err := os.Create(file)
		if err != nil {
			return fmt.Errorf("create %s: %w", file, err)
		}
		if err := page.Render(context.Background(), f); err != nil {
			_ = f.Close()
			return fmt.Errorf("render %s: %w", path, err)
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("close %s: %w", file, err)
		}
	}
	return nil
}
