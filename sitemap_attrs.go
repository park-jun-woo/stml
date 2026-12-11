package stml

// The attributes each sitemap.html element takes.
var (
	navAttrs = map[string]bool{"data-sitemap": true, "data-layout": true, "data-access": true, "data-roles": true, "data-entry": true}
	liAttrs  = map[string]bool{"data-page": true, "data-index": true, "data-menu": true, "data-icon": true, "data-roles": true, "data-access": true}
	aAttrs   = map[string]bool{"href": true}
)

// pageAttrNames are the attributes only pages and layouts read.
var pageAttrNames = map[string]bool{
	"class": true, "data-route": true, "data-feature": true, "data-fetch": true, "data-action": true, "data-component": true,
	"data-outlet": true, "data-in": true, "data-out": true, "data-invalidates": true, "data-redirect": true,
	"data-link": true, "data-nav": true, "data-logout": true,
}
