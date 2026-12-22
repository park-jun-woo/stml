// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package stml

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead             = "STP-001" // frontend directory, its layouts/ or components/ folder, or a file in it cannot be read
	CodeSyntax           = "STP-002" // STML file HTML syntax: element left unclosed, end tag with no open element, or comment not terminated
	CodeTag              = "STP-003" // STML file uses an element outside the STML element set (p, span, input, table, html, <!DOCTYPE>, ...)
	CodeHTMLAttr         = "STP-004" // STML element carries a non-data HTML attribute STML does not read (id, style, on*, href, ...)
	CodeUnknownData      = "STP-005" // STML element carries a data-* attribute STML does not define (data-variant, or an old one such as data-bind)
	CodeFileKind         = "STP-006" // data-* attribute used in a kind of STML file that does not read it (page or layout vs sitemap.html)
	CodeValue            = "STP-007" // STML attribute value does not have the shape the attribute takes (route, operationId, name, class, ...)
	CodeDuplicateAttr    = "STP-008" // STML element carries the same attribute twice
	CodeStructure        = "STP-009" // STML file shape: bad file or contract name, not one root element, or a sitemap.html element out of place
	CodeNotRead          = "STP-010" // file sits where STML does not read it (.html in another folder, other files or .tsx without a contract in components/ other than _ shared modules)
	CodeText             = "STP-011" // page or layout holds text; words are drawn by components
	CodeBlockSyntax      = "STP-012" // data-in or data-out value is not a block ({name: value, ...}) or a ctx reference, or is not quoted with '
	CodeBlockShape       = "STP-013" // block does not fit its element (bare reference where names are needed, non-reference data-out value, nesting too deep)
	CodeBlockDuplicate   = "STP-014" // block writes the same name twice, or data-out writes the same ctx path twice or one inside another
	CodeContractSyntax   = "STP-015" // component contract (components/<name>.yaml): YAML syntax, unknown key, value of the wrong form, or bad name
	CodeContractSchema   = "STP-016" // contract schema: unknown type, $ref with type or not #/components/schemas/<Name>, required name not listed
	CodeRootOnly         = "STV-001" // page attribute (data-route, data-layout, data-access, data-roles, data-feature) below the page root or in a layout
	CodeHost             = "STV-002" // attribute on an element that is not its host (data-in off a call or component, data-redirect off an action, ...)
	CodeSlot             = "STV-009" // <slot> without data-outlet
	CodeCarry            = "STV-018" // ctx["carry"] written by anything but an action with data-redirect, read in a layout, or read when no redirect to the page carries it
	CodeRolesAccess      = "STV-024" // page has roles (its own or from the sitemap) but its access is not auth
	CodeNoTSX            = "STV-025" // component contract has no implementation components/<name>.tsx
	CodeRouteCollision   = "STV-027" // two pages are mounted at the same route (/a/:X and /a/:Y count as one)
	CodeRouteParam       = "STV-028" // ctx["route"]["X"] on a page whose route has no segment :X
	CodeLinkTarget       = "STV-029" // data-link names no page of the frontend directory
	CodeRedirectSegments = "STV-030" // data-redirect goes to a page whose route has segments, which a redirect cannot fill
	CodeRedirectTarget   = "STV-031" // data-redirect names no page of the frontend directory
	CodeOutlet           = "STV-032" // layout has no <slot data-outlet> or more than one
	CodeLayoutRef        = "STV-034" // data-layout on a page root or sitemap block names no layouts/<name>.html
	CodeSitemapPage      = "STV-037" // sitemap.html data-page names no page of the frontend directory
	CodeSitemapItem      = "STV-038" // sitemap.html item with both data-page and <a href>, data-index or data-menu without data-page, or neither page, link nor group
	CodeSitemapDuplicate = "STV-039" // sitemap.html lists the same page twice
	CodeSitemapIndex     = "STV-040" // second data-index among the data-entry blocks or among the other blocks, or an index page with route segments
	CodeUnwrittenKey     = "STV-044" // ctx key is read but nothing in the page (or layout) writes it
	CodeWritePath        = "STV-045" // data-out writes a path it may not (two key levels, a whole reserved key, or a reserved key outside its exception)
	CodeReservedRead     = "STV-046" // reserved key read the wrong way (ctx["session"], ctx["route"] in a layout, or a whole reserved key)
	CodeSharedKey        = "STV-047" // response key written by more than one element
	CodeEventKey         = "STV-048" // event key (written by components) without exactly one writing component and exactly one reading action
	CodeActionTrigger    = "STV-049" // action reads no event key or more than one, or its bare data-in is not an event key or names an event its contract does not type as object or $ref
	CodeKeyCycle         = "STV-050" // ctx keys feed themselves with no user event in between
	CodeInvalidates      = "STV-051" // data-invalidates names an op no data-fetch of the site reads
	CodeNoContract       = "STV-052" // data-component names a component without components/<name>.yaml
	CodeUnknownProp      = "STV-053" // component data-in names a prop its contract does not list
	CodeMissingProp      = "STV-054" // component data-in leaves out a prop its contract requires
	CodeUnknownEvent     = "STV-055" // component data-out names an event its contract does not list
	CodeKindConflict     = "STV-056" // element carries more than one of data-fetch, data-action and data-component
	CodeSegmentUnread    = "STL-007" // route segment :X is read by no ctx["route"]["X"] on the page
	CodeGroupLabel       = "STL-008" // sitemap.html group item has no label text
	CodeUnusedLayout     = "STL-010" // layout is used by no page (by its root or its sitemap block)
	CodeUnreadKey        = "STL-013" // response key is written by a fetch or action but nothing in the page reads it
	CodeUnusedContract   = "STL-014" // component contract is used by no data-component
)
