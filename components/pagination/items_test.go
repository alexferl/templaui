package pagination

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func renderItems(t *testing.T, props ItemsProps) string {
	t.Helper()
	var buf strings.Builder
	if err := PaginationItems(props).Render(context.Background(), &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return buf.String()
}

func TestPageRange(t *testing.T) {
	tests := []struct {
		name       string
		current    int
		total      int
		siblings   int
		boundaries int
		expect     string
	}{
		{name: "No pages", total: 0, expect: ""},
		{name: "Single page", current: 1, total: 1, expect: "1"},
		{name: "Small range shows every page", current: 2, total: 5, expect: "1 2 3 4 5"},
		{name: "First page of a long range", current: 1, total: 20, expect: "1 2 … 20"},
		{name: "Last page of a long range", current: 20, total: 20, expect: "1 … 19 20"},
		{name: "Middle of a long range", current: 10, total: 20, expect: "1 … 9 10 11 … 20"},
		{name: "Near the start", current: 2, total: 20, expect: "1 2 3 … 20"},
		{name: "Near the end", current: 19, total: 20, expect: "1 … 18 19 20"},
		{name: "Two siblings", current: 10, total: 20, siblings: 2, expect: "1 … 8 9 10 11 12 … 20"},
		{name: "Two boundaries", current: 10, total: 20, boundaries: 2, expect: "1 2 … 9 10 11 … 19 20"},
		{name: "Current below one clamps", current: 0, total: 10, expect: "1 2 … 10"},
		{name: "Current above total clamps", current: 99, total: 10, expect: "1 … 9 10"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parts := make([]string, 0)
			for _, entry := range pageRange(tt.current, tt.total, tt.siblings, tt.boundaries) {
				if entry.ellipsis {
					parts = append(parts, "…")
					continue
				}
				parts = append(parts, fmt.Sprint(entry.page))
			}
			got := strings.Join(parts, " ")
			if got != tt.expect {
				t.Errorf("pageRange(%d, %d, %d, %d) = %q, want %q",
					tt.current, tt.total, tt.siblings, tt.boundaries, got, tt.expect)
			}
		})
	}
}

func TestPaginationItems(t *testing.T) {
	href := func(page int) string { return fmt.Sprintf("/posts?page=%d", page) }

	t.Run("Full pagination", func(t *testing.T) {
		got := renderItems(t, ItemsProps{Current: 2, Total: 3, Href: href})
		wants := []string{
			`<nav class="pagination" role="navigation" aria-label="pagination">`,
			`<a href="/posts?page=1" class="pagination-previous">Previous</a>`,
			`<a href="/posts?page=3" class="pagination-next">Next</a>`,
			`<ul class="pagination-list">`,
			`<li><a href="/posts?page=1" class="pagination-link">1</a></li>`,
			`<li><a href="/posts?page=2" class="pagination-link is-current" aria-current="page">2</a></li>`,
			`<li><a href="/posts?page=3" class="pagination-link">3</a></li>`,
			`</ul>`,
		}
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in:\n%s", want, got)
			}
		}
	})

	t.Run("Previous is disabled on the first page", func(t *testing.T) {
		got := renderItems(t, ItemsProps{Current: 1, Total: 3, Href: href})
		if !strings.Contains(got, `<a class="pagination-previous is-disabled" aria-disabled="true" tabindex="-1">Previous</a>`) {
			t.Errorf("previous link is not disabled on the first page:\n%s", got)
		}
		if strings.Contains(got, `pagination-previous is-disabled" href`) {
			t.Errorf("disabled previous link has an href:\n%s", got)
		}
	})

	t.Run("Next is disabled on the last page", func(t *testing.T) {
		got := renderItems(t, ItemsProps{Current: 3, Total: 3, Href: href})
		if !strings.Contains(got, `<a class="pagination-next is-disabled" aria-disabled="true" tabindex="-1">Next</a>`) {
			t.Errorf("next link is not disabled on the last page:\n%s", got)
		}
	})

	t.Run("Ellipsis for long ranges", func(t *testing.T) {
		got := renderItems(t, ItemsProps{Current: 10, Total: 20, Href: href})
		if !strings.Contains(got, `<span class="pagination-ellipsis">…</span>`) {
			t.Errorf("missing ellipsis:\n%s", got)
		}
	})

	t.Run("No previous/next", func(t *testing.T) {
		got := renderItems(t, ItemsProps{Current: 1, Total: 2, NoPreviousNext: true, Href: href})
		if strings.Contains(got, "pagination-previous") || strings.Contains(got, "pagination-next") {
			t.Errorf("previous/next rendered despite NoPreviousNext:\n%s", got)
		}
	})

	t.Run("Custom labels", func(t *testing.T) {
		got := renderItems(t, ItemsProps{
			Current:       2,
			Total:         3,
			Href:          href,
			PreviousLabel: "Zurück",
			NextLabel:     "Weiter",
		})
		for _, want := range []string{">Zurück</a>", ">Weiter</a>"} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in:\n%s", want, got)
			}
		}
	})

	t.Run("Zero total disables both links", func(t *testing.T) {
		got := renderItems(t, ItemsProps{Total: 0, Href: href})
		for _, want := range []string{
			`class="pagination-previous is-disabled"`,
			`class="pagination-next is-disabled"`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in:\n%s", want, got)
			}
		}
	})

	t.Run("Without an href builder links have no href", func(t *testing.T) {
		got := renderItems(t, ItemsProps{Current: 2, Total: 3})
		if strings.Contains(got, `href=`) {
			t.Errorf("links rendered hrefs without a builder:\n%s", got)
		}
	})

	t.Run("Props pass through", func(t *testing.T) {
		got := renderItems(t, ItemsProps{
			ID:        "pager",
			Class:     []string{"custom"},
			AriaLabel: "Pages",
			Alignment: IsCentered,
			Size:      IsSmall,
			IsRounded: true,
			Current:   1,
			Total:     1,
			Href:      href,
		})
		wants := []string{
			`<nav id="pager" class="pagination is-small is-centered is-rounded custom" role="navigation" aria-label="Pages">`,
			`<li><a href="/posts?page=1" class="pagination-link is-current" aria-current="page">1</a></li>`,
		}
		for _, want := range wants {
			if !strings.Contains(got, want) {
				t.Errorf("missing %q in:\n%s", want, got)
			}
		}
	})
}
