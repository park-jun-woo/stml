package stml

// allowedTags is the closed set of elements STML reads: HTML5 elements that
// say what something is, not how it looks. <div> is allowed but linted
// (STL-009); presentation and script elements are not STML. Change the set
// here (RULES.md "허용 요소").
var allowedTags = map[string]bool{
	"main": true, "section": true, "article": true, "aside": true, "header": true, "footer": true, "nav": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true, "p": true, "blockquote": true, "address": true,
	"ul": true, "ol": true, "li": true, "dl": true, "dt": true, "dd": true,
	"table": true, "caption": true, "thead": true, "tbody": true, "tfoot": true, "tr": true, "th": true, "td": true,
	"form": true, "fieldset": true, "legend": true, "label": true, "input": true, "select": true, "option": true,
	"textarea": true, "button": true, "output": true, "search": true, "dialog": true, "details": true, "summary": true,
	"a": true, "span": true, "strong": true, "em": true, "small": true, "time": true, "abbr": true, "mark": true, "code": true, "pre": true,
	"figure": true, "figcaption": true, "img": true, "br": true, "hr": true,
	"template": true, "slot": true, "div": true,
}

// voidTags are the allowed elements that have no content and no end tag.
var voidTags = map[string]bool{"input": true, "img": true, "br": true, "hr": true}

// htmlAttrs lists the non-data attributes STML reads, per element ("*" for
// every element). class holds component classes of style.css only; style,
// id and event handlers are implementation;
// required, min, max, maxlength and pattern are OpenAPI's (request schema).
// Change the set here (RULES.md "허용 속성").
var htmlAttrs = map[string]map[string]bool{
	"*":        {"title": true, "class": true},
	"a":        {"href": true},
	"img":      {"alt": true, "src": true},
	"input":    {"type": true, "placeholder": true, "accept": true, "value": true, "autocomplete": true, "readonly": true, "multiple": true},
	"textarea": {"placeholder": true, "readonly": true},
	"select":   {"multiple": true},
	"option":   {"value": true},
	"button":   {"type": true},
}

// inputTypes are the <input type> values STML reads; each is a widget
// decision the generator follows and a cross rule matches to the schema.
var inputTypes = map[string]bool{
	"text": true, "email": true, "password": true, "number": true, "tel": true, "url": true, "search": true,
	"date": true, "datetime-local": true, "time": true, "month": true,
	"checkbox": true, "radio": true, "file": true, "hidden": true,
}
