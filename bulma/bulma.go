// Package bulma embeds the Bulma stylesheet so applications can serve it
// themselves instead of loading it from a CDN.
//
// Serve the embedded filesystem under the prefix used by
// templaui.BulmaCSSProps.LocalPath, then enable local loading:
//
//	mux.Handle("/static/css/", http.StripPrefix("/static/css/", http.FileServerFS(bulma.FS())))
//
//	@templaui.Document(templaui.DocumentProps{
//		Title: "My App",
//		Bulma: templaui.BulmaCSSProps{UseLocal: true},
//	}) { ... }
//
// The default local path is templaui.DefaultBulmaLocalPath, which is
// "/static/css/" + AssetPath.
//
// Importing this package adds the minified stylesheet to the binary. The root
// templaui package does not embed it, so applications that load Bulma from the
// CDN do not pay for it.
package bulma

import (
	"embed"
	"io/fs"

	bulmaspec "github.com/alexferl/templaui/internal/bulma"
)

const (
	// Version is the Bulma release the embedded stylesheet comes from.
	Version = bulmaspec.Version

	// SRI is the subresource integrity hash of the embedded stylesheet, in
	// the form used by the integrity attribute.
	SRI = bulmaspec.SRI

	// AssetPath is the file name of the embedded stylesheet.
	AssetPath = "bulma.min.css"
)

//go:embed bulma.min.css
var files embed.FS

// FS returns the filesystem containing the embedded Bulma stylesheet. Serve
// it under the prefix used by templaui.BulmaCSSProps.LocalPath.
func FS() fs.FS {
	return files
}
