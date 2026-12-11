package stml

// attrShapes is the value shape of every attribute with a fixed shape, in
// every file kind.
var attrShapes = map[string]valueShape{
	"data-route":       {routeRe, "a route such as / or /posts/:PostID", ""},
	"data-layout":      {pageNameRe, "a layout name (layouts/<name>.html)", ""},
	"data-access":      {accessRe, "auth, guest or public", ""},
	"data-roles":       {roleRe, "a comma list of role names", ","},
	"data-feature":     {featureRe, "a feature name (lower snake_case)", ""},
	"data-fetch":       {opNameRe, "an operationId (PascalCase)", ""},
	"data-action":      {opNameRe, "an operationId (PascalCase)", ""},
	"data-logout":      {opNameRe, "an operationId (PascalCase)", ""},
	"data-component":   {kebabRe, "a component name (kebab-case)", ""},
	"data-redirect":    {pageNameRe, "a page name", ""},
	"data-invalidates": {opNameRe, "a space list of operationIds", " "},
	"data-link":        {pageNameRe, "a space list of page names", " "},
	"data-nav":         {emptyRe, "valueless (write data-nav alone)", ""},
	"data-outlet":      {emptyRe, "valueless (write data-outlet alone)", ""},
	"data-sitemap":     {emptyRe, "valueless (write data-sitemap alone)", ""},
	"data-entry":       {emptyRe, "valueless (write data-entry alone)", ""},
	"data-index":       {emptyRe, "valueless (write data-index alone)", ""},
	"data-page":        {pageNameRe, "a page name", ""},
	"data-icon":        {kebabRe, "an icon name (kebab-case)", ""},
	"data-menu":        {falseRe, `"false" (leave it out to show the item)`, ""},
	"href":             {urlRe, "a URL", ""},
}
