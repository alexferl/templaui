package bulma_test

import (
	"crypto/sha512"
	"encoding/base64"
	"io/fs"
	"testing"

	"github.com/alexferl/templaui"
	"github.com/alexferl/templaui/bulma"
)

func TestEmbeddedStylesheetMatchesConstants(t *testing.T) {
	data, err := fs.ReadFile(bulma.FS(), bulma.AssetPath)
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	sum := sha512.Sum512(data)
	if got, want := "sha512-"+base64.StdEncoding.EncodeToString(sum[:]), bulma.SRI; got != want {
		t.Fatalf("embedded stylesheet hash = %q, want %q", got, want)
	}

	if bulma.Version != templaui.BulmaVersion {
		t.Fatalf("bulma.Version = %q, templaui.BulmaVersion = %q", bulma.Version, templaui.BulmaVersion)
	}
	if bulma.SRI != templaui.BulmaSRI {
		t.Fatalf("bulma.SRI = %q, templaui.BulmaSRI = %q", bulma.SRI, templaui.BulmaSRI)
	}
	if got, want := templaui.DefaultBulmaLocalPath, "/static/css/"+bulma.AssetPath; got != want {
		t.Fatalf("templaui.DefaultBulmaLocalPath = %q, want %q", got, want)
	}
}
