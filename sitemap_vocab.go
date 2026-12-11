package stml

// sitemapVocab are the attributes only sitemap.html reads. data-layout,
// data-access and data-roles are read by both file kinds.
var sitemapVocab = map[string]bool{
	"data-sitemap": true, "data-entry": true, "data-page": true, "data-index": true, "data-menu": true, "data-icon": true,
}
