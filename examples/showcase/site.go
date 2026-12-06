package main

import "strings"

// basePath prefixes internal links when the site is served from a subpath,
// as GitHub Pages project sites are. It is empty when the site is served
// from the domain root.
var basePath string

// link returns an internal path prefixed with the configured base path.
func link(path string) string {
	return basePath + path
}

// normalizeBase turns a -base flag value into either "" or "/prefix".
func normalizeBase(base string) string {
	base = strings.TrimSpace(base)
	if base == "" || base == "/" {
		return ""
	}
	if !strings.HasPrefix(base, "/") {
		base = "/" + base
	}
	return strings.TrimRight(base, "/")
}
