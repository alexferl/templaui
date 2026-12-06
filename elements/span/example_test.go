package span_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexferl/templaui/elements/span"
	"github.com/alexferl/templaui/helpers"
)

func ExampleSpan() {
	s := span.Span(span.SpanProps{
		Class: []string{string(helpers.HasTextPrimary), string(helpers.HasTextWeightBold)},
	})
	var b strings.Builder
	if err := s.Render(context.Background(), &b); err != nil {
		panic(err)
	}

	fmt.Println(b.String())

	// Output:
	// <span class="has-text-primary has-text-weight-bold"></span>
}
