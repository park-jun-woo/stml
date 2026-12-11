//ff:type feature=stml type=model
//ff:what Element — STML 요소 하나(태그, 위치, 속성, 내용, 데이터 맥락과 data-* 선언)
package stml

import "github.com/park-jun-woo/yongol/pkg/diagnostic"

// Element is one element of a page or layout with every data-* attribute it
// carries read into a typed field. A field is nil (or empty) when the
// attribute is absent. The parser reads an attribute wherever it is
// written; whether it is allowed there is a check rule (STV-*, STL-*), so a
// misplaced attribute is reported, never dropped.
//
// Attrs keeps every attribute as written, read or not.
type Element struct {
	Tag      string
	Pos      diagnostic.Pos // the '<' of the start tag
	Attrs    []Attr
	Children []Child
	Scope    Scope // data context of the enclosing elements (filled by the parser)

	// Page root (STV-002 allows these on the root element only).
	Route    *Ref    // data-route: explicit route pattern "/a/:X"
	Layout   *Ref    // data-layout: layout name
	Access   *Access // data-access
	Roles    []Ref   // data-roles: comma-separated roles
	Features []Ref   // data-feature: space-separated features.yaml feature ids
	Contract *Ref    // data-contract: the hand-written React component implementing the page

	// Data display.
	Fetch       *Ref       // data-fetch: GET operationId
	Params      []Param    // data-param-*
	DefaultSort *SortOrder // data-default-sort
	Each        *Ref       // data-each: array field path
	Bind        *Ref       // data-bind: response field path
	Format      *Ref       // data-format: display format (closed set)
	State       *Guard     // data-state: show when true
	Allowed     *Ref       // data-allowed: response field holding the server's verdict for the action

	// Search, filter, sort (URL query).
	SearchFor  *Ref      // data-for on <search>: the fetch operationId the inputs feed
	QueryParam *Ref      // data-param on a <search> control: URL query name
	SortKey    *Ref      // data-sort-key on a header cell: value of the sort query
	LinkQuery  []Binding // data-link-query: "<source> -> <query name>"

	// Mutation.
	Action         *Ref       // data-action: non-GET operationId
	Field          *Ref       // data-field: request body field (path inside enclosing fieldsets)
	Repeat         *Repeat    // data-min / data-max on a fieldset data-field
	Options        *Ref       // data-options: GET operationId listing the choices of a select
	OptionValue    *Ref       // data-option-value: item field used as the value
	OptionLabel    *Ref       // data-option-label: item field shown as the label
	Invalidates    []Ref      // data-invalidates: GET operationIds refetched on success
	Redirect       *Ref       // data-redirect: "/path" or page name
	RedirectParams []Binding  // data-redirect-params
	Captures       []Capture  // data-capture
	Prefill        *Ref       // data-prefill: same-page fetch whose response seeds the form
	EnabledWhen    *Guard     // data-enabled-when
	Confirm        *Confirm   // data-confirm
	Match          *Source    // data-match: value the user must type to confirm
	ConfirmInput   bool       // data-confirm-input
	Reauth         bool       // data-reauth: re-authenticate before submitting
	Trigger        *Ref       // data-trigger="load": run when the page opens
	StripQuery     []Ref      // data-strip-query: query names removed from the address bar
	OnError        *ErrorCase // data-on-error
	ErrorField     *Ref       // data-error-field: input the error message belongs to
	TreatAs        *Ref       // data-treat-as="success"
	OnSuccess      bool       // data-on-success: success message
	Outcome        *Outcome   // data-outcome on <template>
	Carry          []Ref      // data-carry: response fields carried to the redirect target

	// Navigation.
	Link       *Ref      // data-link: target page name
	LinkParams []Binding // data-link-params

	// Island (hand-written React behind a declared contract).
	Component *Ref      // data-component
	Props     []Binding // data-props: "<prop> <- <source>"
	Emit      []Binding // data-emit: "<event> -> <field>"
	Uses      []Ref     // data-uses: operationIds the component calls
	Reason    string    // data-reason: why STML cannot express it

	// Classes are the component classes of class="…", each with its
	// position: names declared in style.css @layer components (checked
	// across SSOTs), never utilities. Look is decided there, not here.
	Classes []Ref

	// Layout.
	Outlet bool // data-outlet on <slot>
	Nav    *Ref // data-nav: menu entry target (page name or "/path")
	Logout *Ref // data-logout: server logout operationId ("" when valueless)
}
