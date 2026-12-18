package templaui

import bulmaspec "github.com/alexferl/templaui/internal/bulma"

// BulmaVersion is the Bulma release that Document loads from the CDN by
// default.
const BulmaVersion = bulmaspec.Version

// BulmaSRI is the subresource integrity hash for the stylesheet loaded from
// the CDN by default. It matches BulmaVersion.
const BulmaSRI = bulmaspec.SRI

// DefaultBulmaLocalPath is the stylesheet path BulmaCSS emits when UseLocal
// is set without LocalPath.
const DefaultBulmaLocalPath = "/static/css/bulma.min.css"

// bulmaCDNBaseURL is the cdnjs directory that holds Bulma release
// stylesheets.
const bulmaCDNBaseURL = "https://cdnjs.cloudflare.com/ajax/libs/bulma/"
