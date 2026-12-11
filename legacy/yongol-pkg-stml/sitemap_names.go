package stml

// sitemapNames is the sitemap vocabulary (on nav, li and the dynamic
// group's ul), so a misplaced one is reported as misplaced, not unknown.
var sitemapNames = map[string]bool{
	"data-sitemap": true, "data-entry": true, "data-page": true, "data-index": true, "data-menu": true,
	"data-icon": true, "data-crumb-field": true, "data-label-field": true,
}
