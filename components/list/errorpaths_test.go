package list

import (
	"context"
	"errors"
	"testing"

	"github.com/a-h/templ"
	"github.com/a-h/templ/runtime"
)

var errRender = errors.New("render failed")

// failWriter always returns an error, so rendering to it exercises the
// template's I/O error handling.
type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errRender }

// stickyBuffer returns a templ buffer that is already in an error state:
// its first flush fails, and every later write fails too. Rendering to it
// exercises the error-return branch after each write statement.
func stickyBuffer() *runtime.Buffer {
	buf := &runtime.Buffer{}
	buf.Reset(failWriter{})
	_, _ = buf.Write(make([]byte, runtime.DefaultBufferSize+1))
	return buf
}

// renderFailing renders c against every failure mode this package can
// produce. A second sticky render is needed because the first one poisons
// only the outer buffer; template elements use a separate writer.
func renderFailing(c templ.Component) {
	_ = c.Render(context.Background(), failWriter{})
	_ = c.Render(context.Background(), stickyBuffer())
	_ = c.Render(context.Background(), stickyBuffer())
}

func TestListItemErrorPaths(t *testing.T) {
	for _, p := range []ListItemProps{
		{},
		{ID: "i", Class: []string{"c"}, Attributes: templ.Attributes{"data-k": "v"}},
	} {
		renderFailing(ListItem(p))
	}
}

func TestListErrorPaths(t *testing.T) {
	renderer := func(s string) templ.Component { return templ.NopComponent }
	shapes := []ListProps[string]{
		{},
		{Items: []string{"a"}},
		{ID: "i", Class: []string{"c"}, Attributes: templ.Attributes{"data-k": "v"}, Items: []string{"a"}},
		{Items: []string{"a"}, IsOrdered: true},
		{Items: []string{"a"}, IsOrdered: true, ID: "i", Class: []string{"c"}, Attributes: templ.Attributes{"data-k": "v"}},
		{Items: []string{"a"}, IsOrdered: true, Render: renderer},
		{Items: []string{"a"}, Render: renderer},
	}
	for _, p := range shapes {
		renderFailing(List(p))
	}
}

// TestListCancelledContext covers the context error branch.
func TestListCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_ = List(ListProps[string]{Items: []string{"a"}}).Render(ctx, stickyBuffer())
	_ = ListItem(ListItemProps{}).Render(ctx, stickyBuffer())
}
