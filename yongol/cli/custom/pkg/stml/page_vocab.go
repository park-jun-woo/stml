package stml

// pageVocab is the attribute vocabulary of page and layout elements, each
// with what reading it does to the element. Where an attribute may stand
// (page root, host kind) is checked by Check.
var pageVocab = map[string]func(*fileReader, *Element, Attr){
	"class":            (*fileReader).readClass,
	"data-route":       (*fileReader).keep,
	"data-layout":      (*fileReader).keep,
	"data-access":      (*fileReader).keep,
	"data-roles":       (*fileReader).keep,
	"data-feature":     (*fileReader).keep,
	"data-fetch":       (*fileReader).keep,
	"data-action":      (*fileReader).keep,
	"data-component":   (*fileReader).keep,
	"data-outlet":      (*fileReader).keep,
	"data-in":          (*fileReader).readIn,
	"data-out":         (*fileReader).readOut,
	"data-invalidates": (*fileReader).readInvalidates,
	"data-redirect":    (*fileReader).readRedirect,
	"data-link":        (*fileReader).readLink,
	"data-nav":         (*fileReader).readNav,
	"data-logout":      (*fileReader).readLogout,
}
