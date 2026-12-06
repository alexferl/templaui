package style

import "testing"

type TestSize string

const testLarge TestSize = "is-large"

func TestClass(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"zero value", Class{}.String(), ""},
		{"new", New("button").String(), "button"},
		{"add enabled", New("button").Add("is-primary", true).String(), "button is-primary"},
		{"add disabled", New("button").Add("is-primary", false).String(), "button"},
		{"add empty", New("button").Add("", true).String(), "button"},
		{"add typed constant", New("button").Add(testLarge, true).String(), "button is-large"},
		{"add all", New("button").AddAll([]string{"a", "b"}).String(), "button a b"},
		{"chained", New("button").Add(IsLarge, true).Add("is-loading", false).AddAll([]string{"x"}).String(), "button is-large x"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestClassDoesNotMutateInput(t *testing.T) {
	base := []string{"a"}
	_ = New("button").AddAll(base).Add("b", true)
	if len(base) != 1 || base[0] != "a" {
		t.Errorf("input slice was mutated: %v", base)
	}
}

func BenchmarkClassString(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = New("button").Add(testLarge, true).Add("is-loading", false).AddAll([]string{"a", "b"}).String()
	}
}
