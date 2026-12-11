package stml

// utilityWords are Tailwind utilities written without a value. A component
// class may not take one of these names: style.css could not declare it
// without shadowing the utility.
var utilityWords = map[string]bool{
	"flex": true, "grid": true, "block": true, "inline": true, "inline-block": true, "inline-flex": true, "inline-grid": true,
	"hidden": true, "contents": true, "table": true, "flow-root": true, "static": true, "fixed": true, "absolute": true,
	"relative": true, "sticky": true, "visible": true, "invisible": true, "collapse": true, "truncate": true,
	"italic": true, "not-italic": true, "underline": true, "overline": true, "line-through": true, "no-underline": true,
	"uppercase": true, "lowercase": true, "capitalize": true, "normal-case": true, "antialiased": true,
	"subpixel-antialiased": true, "container": true, "sr-only": true, "not-sr-only": true, "isolate": true,
	"grow": true, "shrink": true, "border": true, "rounded": true, "shadow": true, "ring": true, "outline": true,
	"transition": true, "transform": true, "filter": true, "resize": true, "blur": true, "invert": true, "grayscale": true,
}

// utilityPrefixes are the Tailwind utility namespaces ("<prefix>-<value>",
// optionally negated with a leading "-"). A component class may not start
// with one: "p-4", "grid-cols-2", "bg-background", "text-sm" are utilities.
var utilityPrefixes = []string{
	"p", "px", "py", "pt", "pr", "pb", "pl", "ps", "pe", "m", "mx", "my", "mt", "mr", "mb", "ml", "ms", "me",
	"space", "gap", "w", "h", "min", "max", "size", "inset", "top", "right", "bottom", "left", "start", "end", "z",
	"order", "col", "row", "grid", "auto", "basis", "grow", "shrink", "flex", "text", "font", "leading", "tracking",
	"bg", "from", "via", "to", "border", "rounded", "ring", "outline", "shadow", "opacity", "fill", "stroke",
	"divide", "translate", "rotate", "scale", "skew", "origin", "cursor", "select", "overflow", "overscroll",
	"object", "aspect", "columns", "items", "justify", "content", "self", "place", "decoration", "underline",
	"indent", "align", "whitespace", "break", "line", "list", "transition", "duration", "ease", "delay",
	"animate", "blur", "brightness", "contrast", "grayscale", "invert", "saturate", "sepia", "backdrop",
	"accent", "caret", "scroll", "snap", "touch", "will", "float", "clear", "box", "display", "drop", "hue",
	"mix", "table", "tab", "pointer", "user", "sr", "not", "inline", "block", "visible", "isolation",
}
