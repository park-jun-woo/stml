// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package stml

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead          = "STP-001" // frontend directory, its layouts/ or components/ folder, or a file in it cannot be read
	CodeSyntax        = "STP-002" // STML file HTML syntax: element left unclosed, end tag with no open element, or comment/markup not terminated
	CodeTag           = "STP-003" // STML file uses an HTML element outside the STML element set (b, i, script, style, html, body, <!DOCTYPE>, ...)
	CodeHTMLAttr      = "STP-004" // STML element carries a non-data HTML attribute STML does not read (style, id, on*, required, maxlength, ...)
	CodeUnknownData   = "STP-005" // STML element carries a data-* attribute that GRAMMAR.md does not define (e.g. data-variant)
	CodeFileKind      = "STP-006" // data-* attribute used in a kind of STML file that does not read it (page, layout or sitemap.html)
	CodeValue         = "STP-007" // STML attribute value does not have the shape the attribute takes (route, operationId, condition, class, ...)
	CodeDuplicateAttr = "STP-008" // STML element carries the same attribute twice
	CodeStructure     = "STP-009" // STML file shape: file name not a page name, not one root element, text outside the root, or bad sitemap.html tree
	CodeNotRead       = "STP-010" // .html file sits in a directory STML does not read (only the frontend directory and its layouts/ are read)
	CodeSTV001        = "STV-001" // page-level attribute (data-route, data-layout, data-access, ...) on an STML page element below the page root
	CodeSTV002        = "STV-002" // STML attribute sits on an element that is not its host (e.g. data-redirect on a <p>, data-sort-key off a <th>)
	CodeSTV003        = "STV-003" // action-scoped attribute (data-field, data-on-error, data-outcome, ...) on an STML page outside every data-action
	CodeSTV004        = "STV-004" // STML element carries both data-link and data-action
	CodeSTV005        = "STV-005" // data-action or data-fetch nested inside another data-action element on an STML page
	CodeSTV006        = "STV-006" // data-bind, data-each or data-sort-key on an STML page has no enclosing data-fetch
	CodeSTV007        = "STV-007" // item.* reference on an STML page outside every data-each
	CodeSTV008        = "STV-008" // data-param control outside a <search data-for>, or data-confirm-input outside a <dialog data-confirm>
	CodeSTV009        = "STV-009" // <template> without data-outcome, <slot> without data-outlet, or <search> without data-for
	CodeSTV010        = "STV-010" // data-prefill names an op that is not a data-fetch of the same STML page
	CodeSTV011        = "STV-011" // condition <Op>.x on an STML page names an op that is not a data-fetch of that page
	CodeSTV012        = "STV-012" // <search data-for> names no data-fetch of the page, or that fetch does not read a control's query.<name>
	CodeSTV013        = "STV-013" // data-link-query passes a query.<name> that the target STML page does not read
	CodeSTV014        = "STV-014" // sort header (data-sort-key) or data-default-sort whose data-fetch does not read query.sort
	CodeSTV015        = "STV-015" // data-error-field names no data-field of the enclosing data-action
	CodeSTV016        = "STV-016" // same data-on-error case (status, status:code or catch-all) declared twice in one data-action
	CodeSTV017        = "STV-017" // data-outcome branches: a branch lacks data-redirect, no or a second "*" branch, or data-redirect on the action itself
	CodeSTV018        = "STV-018" // data-carry without a data-redirect to a page name, or a page reads a carry.<name> no redirect carries
	CodeSTV019        = "STV-019" // two inputs in one data-action name the same data-field (only radios and valued checkboxes may share one)
	CodeSTV020        = "STV-020" // data-confirm misshaped (empty on an action, message on a dialog, incomplete type-match, stray data-match) or repeated
	CodeSTV021        = "STV-021" // data-trigger="load" action contains a data-field input the user can never fill
	CodeSTV022        = "STV-022" // data-min is greater than data-max on a repeated data-field
	CodeSTV023        = "STV-023" // <input type="radio" data-field> has no value attribute
	CodeSTV024        = "STV-024" // data-roles on a page root or sitemap.html entry whose data-access is not auth
	CodeSTV025        = "STV-025" // data-component island has no components/<Name>.tsx in the frontend directory
	CodeSTV026        = "STV-026" // contract-only page (data-contract) contains text, which only its hand-written React may render
	CodeSTV027        = "STV-027" // two STML pages are mounted at the same data-route (/a/:X and /a/:Y count as one)
	CodeSTV028        = "STV-028" // route.<Name> on an STML page is not a segment of that page's data-route
	CodeSTV029        = "STV-029" // data-link names no page file (<name>.html) in the frontend directory
	CodeSTV030        = "STV-030" // data-link-params / data-redirect-params leave a required target route segment unfilled, fill one twice, or name none
	CodeSTV031        = "STV-031" // data-redirect names neither a page nor a path some page is mounted at, or data-redirect-params follows a static path
	CodeSTV032        = "STV-032" // layout file has no <slot data-outlet> or more than one
	CodeSTV033        = "STV-033" // layout file contains a second data-logout element
	CodeSTV034        = "STV-034" // data-layout on an STML page names no layouts/<name>.html file
	CodeSTV035        = "STV-035" // layout uses data-nav although sitemap.html exists and declares the menu
	CodeSTV036        = "STV-036" // data-nav in a layout names no page or mounted path, or a page whose route has required segments
	CodeSTV037        = "STV-037" // sitemap.html data-page names no page file in the frontend directory
	CodeSTV038        = "STV-038" // sitemap.html entry has both data-page and <a href>, or page-only attributes (data-index, data-menu, ...) without data-page
	CodeSTV039        = "STV-039" // sitemap.html lists the same data-page twice
	CodeSTV040        = "STV-040" // sitemap.html has a second data-index, or the data-index page's route has required segments
	CodeSTV041        = "STV-041" // sitemap.html dynamic menu <ul> lacks data-fetch, data-each, data-link or data-label-field, or is in a data-entry block
	CodeSTV042        = "STV-042" // data-access on a page root contradicts the access sitemap.html gives that page
	CodeSTV043        = "STV-043" // sitemap.html data-crumb-field entry points to a page that declares no data-fetch
	CodeOverride      = "STL-001" // <!-- @override --> comment in an STML file is no longer read
	CodeSTL002        = "STL-002" // data-strip-query names a query.<name> the STML page does not read
	CodeSTL003        = "STL-003" // island (data-component) has no data-reason saying why STML cannot express it
	CodeSTL004        = "STL-004" // same data-component island declared with different data-uses at two places
	CodeSTL005        = "STL-005" // island (data-component) on a contract-only page (data-contract)
	CodeSTL006        = "STL-006" // contract-only page (data-contract) declares no data-fetch, data-action or data-uses
	CodeSTL007        = "STL-007" // data-route segment :<Name> is read by no route.<Name> on the page
	CodeSTL008        = "STL-008" // sitemap.html group <li> has no label text
	CodeSTL009        = "STL-009" // STML page uses a <div>, which says nothing about its content
	CodeSTL010        = "STL-010" // layout file is used by no page root and no sitemap block
	CodeSTL011        = "STL-011" // sitemap.html menu draws pages but the site has no layout to show it in
	CodeSTL012        = "STL-012" // page is reached from no menu entry, index, entry block or link
)
