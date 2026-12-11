package stml

// sourceForms is how each source kind is written, for messages.
var sourceForms = map[SourceKind]string{
	SourceRoute:   "route.<Name>",
	SourceItem:    "item.<field>",
	SourceQuery:   "query.<name>",
	SourceCarry:   "carry.<name>",
	SourceMe:      "me.<claim>",
	SourceEnv:     "env.<flag>",
	SourceOp:      "<Op>.<field>",
	SourceField:   "<field>",
	SourceLiteral: "'text' or a number",
	SourceEvent:   "<event>",
}
