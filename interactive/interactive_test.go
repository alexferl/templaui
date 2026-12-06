package interactive

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return b.String()
}

func TestScriptsContainExpectedLogic(t *testing.T) {
	tests := []struct {
		name  string
		comp  templ.Component
		wants []string
	}{
		{"Toggle", Toggle("x"), []string{"classList.toggle('is-active')", `"x"`}},
		{"Add", Add("x"), []string{"classList.add('is-active')", `"x"`}},
		{"Remove", Remove("x"), []string{"classList.remove('is-active')", `"x"`}},
		{"FileName", FileName("in", "out"), []string{"files", "textContent", `"in"`, `"out"`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := render(t, tt.comp)
			for _, want := range tt.wants {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in:\n%s", want, got)
				}
			}
		})
	}
}

func TestBehaviorScripts(t *testing.T) {
	tests := []struct {
		name string
		cs   templ.ComponentScript
		want []string
	}{
		{
			name: "DropdownScript",
			cs:   DropdownScript("dropdown"),
			want: []string{"setActive", "aria-expanded", "closest('.dropdown-item')", "!el.contains(event.target)", "'Escape'"},
		},
		{
			name: "NavbarScript",
			cs:   NavbarScript("navbar-menu"),
			want: []string{"closest('.navbar-item')", "closest('.navbar-burger')", "'Escape'", "aria-expanded", "setActive"},
		},
		{
			name: "ModalScript",
			cs:   ModalScript("modal"),
			want: []string{"MutationObserver", "lastFocus.focus()", "modal-background", "modal-close", "'Escape'", "focusableSelector", "'Tab'", "tabindex"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, want := range tt.want {
				if !strings.Contains(tt.cs.Function, want) {
					t.Errorf("missing %q in function:\n%s", want, tt.cs.Function)
				}
			}
		})
	}
}

func TestScriptsAreUsableAsHandlers(t *testing.T) {
	// The exported script values are meant to be used directly as event
	// handlers, so they must carry a generated name, a function body, and
	// an HTML-escaped call expression.
	tests := []struct {
		name string
		cs   templ.ComponentScript
	}{
		{"ToggleScript", ToggleScript("menu")},
		{"AddScript", AddScript("modal")},
		{"RemoveScript", RemoveScript("modal")},
		{"DropdownScript", DropdownScript("dropdown")},
		{"NavbarScript", NavbarScript("navbar-menu")},
		{"ModalScript", ModalScript("modal")},
		{"FileScript", FileScript("in", "out")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.cs.Name == "" {
				t.Error("script has no generated name")
			}
			if !strings.Contains(tt.cs.Function, "document.getElementById") {
				t.Errorf("unexpected function body: %s", tt.cs.Function)
			}
			if !strings.Contains(tt.cs.Call, tt.cs.Name) {
				t.Errorf("call %q does not invoke %q", tt.cs.Call, tt.cs.Name)
			}
		})
	}
}
