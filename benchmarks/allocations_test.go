package benchmarks_test

import (
	"context"
	"io"
	"testing"

	"github.com/alexferl/templaui/elements/button"
	"github.com/alexferl/templaui/internal/style"

	"github.com/a-h/templ"
)

// allocsPerRender returns the number of allocations for one render.
func allocsPerRender(c templ.Component) float64 {
	return testing.AllocsPerRun(100, func() {
		_ = c.Render(context.Background(), io.Discard)
	})
}

// raceExtra is the additional allocation count observed under -race.
//
// The race detector instruments every memory access, and templ's render
// path picks up a small number of extra allocations as a result. Under
// concurrent package scheduling, AllocsPerRun rounds those up by an extra
// object now and then, so the budget leaves one object of headroom. CI
// runs with -race, so budgets are adjusted rather than loosened for
// everyone.
func raceExtra() float64 {
	if raceEnabled {
		return 3
	}
	return 0
}

func budget(base float64) float64 {
	return base + raceExtra()
}

// These limits are regression guards rather than targets. Allocation
// counts are stable for a given build mode, so they can be asserted in CI.
// Raise a limit only together with a measured reason.
func TestAllocationBudget(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
		base float64
	}{
		{
			name: "button zero props",
			comp: button.Button(),
			// Was 21 before the class builder was rewritten, then 9 before
			// Button shared one class helper across all element kinds.
			base: 8,
		},
		{
			name: "button full",
			comp: button.Button(button.ButtonProps{
				ID:          "submit",
				Color:       button.IsPrimary,
				Size:        button.IsLarge,
				IsRounded:   true,
				IsFullwidth: true,
				Class:       []string{"a", "b"},
			}),
			// Was 25 before the class builder was rewritten, then 14 before
			// Button shared one class helper across all element kinds.
			base: 13,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limit := budget(tt.base)
			if got := allocsPerRender(tt.comp); got > limit {
				t.Errorf("%s allocates %.0f objects per render, budget is %.0f", tt.name, got, limit)
			}
		})
	}
}

// TestClassBuilderAllocations guards the shared class helper, which is on
// the hot path of every component. An earlier version routed through
// templ.CSSClasses and cost about 21 allocations per class attribute.
func TestClassBuilderAllocations(t *testing.T) {
	limit := budget(4)
	got := testing.AllocsPerRun(100, func() {
		_ = style.New("button").
			Add("is-primary", true).
			Add("is-large", true).
			Add("is-loading", false).
			AddAll([]string{"a", "b"}).
			String()
	})
	if got > limit {
		t.Errorf("class builder allocates %.0f objects, budget is %.0f", got, limit)
	}
}
