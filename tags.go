package stml

// skeletonTags are the elements a page or a layout may use: structure
// only. Everything drawn is a component (data-component). Layouts may also
// use <slot data-outlet>.
var skeletonTags = map[string]bool{
	"main": true, "section": true, "article": true, "aside": true, "header": true, "footer": true,
	"nav": true, "form": true, "div": true, "search": true, "dialog": true, "ul": true, "li": true,
}

// sitemapTags are the elements of sitemap.html.
var sitemapTags = map[string]bool{"nav": true, "ul": true, "li": true, "a": true}

// voidTags are the HTML elements that have no end tag. None is an STML
// element; knowing them keeps one wrong tag from cascading into "not
// closed" reports.
var voidTags = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true,
	"input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true,
}
