package stml

// oldVocab sorts the attributes of the old STML by what replaced them
// (oldVocabAdvice): block (data-in / data-out), component (the component
// draws or decides it), query (a component event writes ctx["query"]),
// session, carry, or gone.
var oldVocab = map[string]string{
	"data-param-*": "block", "data-field": "block", "data-props": "block", "data-emit": "block",
	"data-redirect-params": "block", "data-link-params": "block", "data-link-query": "block",
	"data-capture": "session", "data-carry": "carry",
	"data-bind": "component", "data-format": "component", "data-each": "component",
	"data-state": "component", "data-enabled-when": "component", "data-outcome": "component",
	"data-on-error": "component", "data-on-success": "component", "data-error-field": "component",
	"data-treat-as": "component", "data-confirm": "component", "data-reauth": "component",
	"data-trigger": "component", "data-strip-query": "component", "data-prefill": "component",
	"data-options": "component", "data-match": "component", "data-confirm-input": "component",
	"data-for": "query", "data-param": "query", "data-sort-key": "query", "data-default-sort": "query",
	"data-reason": "gone", "data-contract": "gone", "data-uses": "gone",
	"data-label-field": "gone", "data-crumb-field": "gone",
}
