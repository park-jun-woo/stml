package stml

// Value shape descriptions for messages.
const (
	whatOp      = "an operationId (PascalCase)"
	whatComp    = "a component name (PascalCase)"
	whatPage    = "a page name (file name without .html)"
	whatTarget  = `a page name or a path starting with "/"`
	whatField   = "a field path"
	whatIdent   = "a field name"
	whatQuery   = "a query parameter name"
	whatFeature = "a features.yaml feature id (snake_case)"
	whatKebab   = "a kebab-case name"
)

// Mapping attribute grammars.
var (
	linkParamsSpec     = bindingSpec{arrow: "->", kinds: []SourceKind{SourceItem, SourceRoute}, to: isIdent, toWhat: "a route segment name", optionalTo: true}
	redirectParamsSpec = bindingSpec{arrow: "->", kinds: []SourceKind{SourceField, SourceRoute, SourceQuery}, to: isIdent, toWhat: "a route segment name", optionalTo: true}
	linkQuerySpec      = bindingSpec{arrow: "->", kinds: []SourceKind{SourceItem, SourceRoute, SourceQuery, SourceLiteral}, to: isQueryName, toWhat: whatQuery}
	propsSpec          = bindingSpec{arrow: "<-", kinds: []SourceKind{SourceField, SourceItem, SourceRoute, SourceQuery, SourceCarry, SourceMe, SourceLiteral}, to: isIdent, toWhat: "a prop name"}
	emitSpec           = bindingSpec{arrow: "->", kinds: []SourceKind{SourceEvent}, to: isFieldPath, toWhat: "a request field"}
)

// vocabulary is the page and layout data-* vocabulary (data-param-* is read
// by readParam). The sitemap vocabulary is read by the sitemap builder.
// RULES.md "어휘" is its prose form.
var vocabulary = map[string]vocab{
	// Page root.
	"data-route":    {refAttr(isRoutePattern, `a route pattern ("/a/:Name")`, func(e *Element, r *Ref) { e.Route = r }), kindPage},
	"data-layout":   {refAttr(isPageName, "a layout name", func(e *Element, r *Ref) { e.Layout = r }), kindPage},
	"data-access":   {func(d *decorator, e *Element, a Attr) { e.Access = d.access(a) }, kindPage},
	"data-roles":    {listAttr(",", isRole, "a role", func(e *Element, r []Ref) { e.Roles = r }), kindPage},
	"data-feature":  {listAttr("", isFeatureID, whatFeature, func(e *Element, r []Ref) { e.Features = r }), kindPage},
	"data-contract": {refAttr(isOpName, whatComp, func(e *Element, r *Ref) { e.Contract = r }), kindPage},

	// Data display.
	"data-fetch":        {refAttr(isOpName, whatOp, func(e *Element, r *Ref) { e.Fetch = r }), kindPage},
	"data-default-sort": {readDefaultSort, kindPage},
	"data-each":         {refAttr(isFieldPath, whatField, func(e *Element, r *Ref) { e.Each = r }), kindPage},
	"data-bind":         {refAttr(isFieldPath, whatField, func(e *Element, r *Ref) { e.Bind = r }), kindPage},
	"data-format":       {refAttr(func(v string) bool { return formats[v] }, "a format (RULES.md \"표시 형식\")", func(e *Element, r *Ref) { e.Format = r }), kindPage},
	"data-state":        {guardAttr(func(e *Element, g *Guard) { e.State = g }), kindPage},
	"data-allowed":      {refAttr(isFieldPath, whatField, func(e *Element, r *Ref) { e.Allowed = r }), kindPage},

	// Search, filter, sort.
	"data-for":        {refAttr(isOpName, whatOp, func(e *Element, r *Ref) { e.SearchFor = r }), kindPage},
	"data-param":      {refAttr(isQueryName, whatQuery, func(e *Element, r *Ref) { e.QueryParam = r }), kindPage},
	"data-sort-key":   {refAttr(isQueryName, "a sort key", func(e *Element, r *Ref) { e.SortKey = r }), kindPage},
	"data-link-query": {bindingAttr(linkQuerySpec, func(e *Element, b []Binding) { e.LinkQuery = b }), kindPage},

	// Mutation.
	"data-action":          {refAttr(isOpName, whatOp, func(e *Element, r *Ref) { e.Action = r }), kindPage},
	"data-field":           {refAttr(isIdent, whatIdent, func(e *Element, r *Ref) { e.Field = r }), kindPage},
	"data-min":             {repeatAttr(false), kindPage},
	"data-max":             {repeatAttr(true), kindPage},
	"data-options":         {refAttr(isOpName, whatOp, func(e *Element, r *Ref) { e.Options = r }), kindPage},
	"data-option-value":    {refAttr(isFieldPath, whatField, func(e *Element, r *Ref) { e.OptionValue = r }), kindPage},
	"data-option-label":    {refAttr(isFieldPath, whatField, func(e *Element, r *Ref) { e.OptionLabel = r }), kindPage},
	"data-invalidates":     {listAttr("", isOpName, whatOp, func(e *Element, r []Ref) { e.Invalidates = r }), kindPage},
	"data-redirect":        {refAttr(isTarget, whatTarget, func(e *Element, r *Ref) { e.Redirect = r }), kindPage},
	"data-redirect-params": {bindingAttr(redirectParamsSpec, func(e *Element, b []Binding) { e.RedirectParams = b }), kindPage},
	"data-capture":         {readCapture, kindPage},
	"data-prefill":         {refAttr(isOpName, whatOp, func(e *Element, r *Ref) { e.Prefill = r }), kindPage},
	"data-enabled-when":    {guardAttr(func(e *Element, g *Guard) { e.EnabledWhen = g }), kindPage},
	"data-confirm":         {readConfirm, kindPage},
	"data-match":           {readMatch, kindPage},
	"data-confirm-input":   {markAttr(func(e *Element) { e.ConfirmInput = true }), kindPage},
	"data-reauth":          {markAttr(func(e *Element) { e.Reauth = true }), kindPage},
	"data-trigger":         {refAttr(func(v string) bool { return v == "load" }, `"load"`, func(e *Element, r *Ref) { e.Trigger = r }), kindPage},
	"data-strip-query":     {listAttr("", isQueryName, whatQuery, func(e *Element, r []Ref) { e.StripQuery = r }), kindPage},
	"data-on-error":        {readOnError, kindPage},
	"data-error-field":     {refAttr(isIdent, whatIdent, func(e *Element, r *Ref) { e.ErrorField = r }), kindPage},
	"data-treat-as":        {refAttr(func(v string) bool { return v == "success" }, `"success"`, func(e *Element, r *Ref) { e.TreatAs = r }), kindPage},
	"data-on-success":      {markAttr(func(e *Element) { e.OnSuccess = true }), kindPage},
	"data-outcome":         {readOutcome, kindPage},
	"data-carry":           {listAttr("", isIdent, whatIdent, func(e *Element, r []Ref) { e.Carry = r }), kindPage},

	// Navigation.
	"data-link":        {refAttr(isPageName, whatPage, func(e *Element, r *Ref) { e.Link = r }), kindPage + " " + kindLayout},
	"data-link-params": {bindingAttr(linkParamsSpec, func(e *Element, b []Binding) { e.LinkParams = b }), kindPage + " " + kindLayout},

	// Island.
	"data-component": {refAttr(isOpName, whatComp, func(e *Element, r *Ref) { e.Component = r }), kindPage + " " + kindLayout},
	"data-props":     {bindingAttr(propsSpec, func(e *Element, b []Binding) { e.Props = b }), kindPage + " " + kindLayout},
	"data-emit":      {bindingAttr(emitSpec, func(e *Element, b []Binding) { e.Emit = b }), kindPage},
	"data-uses":      {listAttr("", isOpName, whatOp, func(e *Element, r []Ref) { e.Uses = r }), kindPage + " " + kindLayout},
	"data-reason":    {readReason, kindPage + " " + kindLayout},

	// Layout.
	"data-outlet": {markAttr(func(e *Element) { e.Outlet = true }), kindLayout},
	"data-nav":    {refAttr(isTarget, whatTarget, func(e *Element, r *Ref) { e.Nav = r }), kindLayout},
	"data-logout": {readLogout, kindLayout},
}
