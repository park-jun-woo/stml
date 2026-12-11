package stml

// markerKinds are the attributes that make an element a call or a
// component; an element has at most one.
var markerKinds = map[string]Kind{"data-fetch": KindFetch, "data-action": KindAction, "data-component": KindComponent}
