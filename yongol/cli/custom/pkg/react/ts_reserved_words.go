//ff:type feature=react type=model
//ff:what tsReservedWords — TS/JS 예약어·문맥 키워드(ctx 키에서 나온 지역 이름은 이 이름을 쓰지 않는다)
package react

// tsReservedWords are the JavaScript and TypeScript reserved words, strict
// mode reserved words and contextual keywords a const name cannot (or
// should not) be. A ctx key with such a name gets a numbered name instead.
var tsReservedWords = []string{
	"break", "case", "catch", "class", "const", "continue", "debugger", "default", "delete", "do",
	"else", "enum", "export", "extends", "false", "finally", "for", "function", "if", "import",
	"in", "instanceof", "new", "null", "return", "super", "switch", "this", "throw", "true",
	"try", "typeof", "var", "void", "while", "with",
	"implements", "interface", "let", "package", "private", "protected", "public", "static", "yield",
	"await", "async", "arguments", "eval", "as", "any", "boolean", "number", "string", "symbol",
	"bigint", "never", "object", "unknown", "type", "declare", "namespace", "module", "keyof",
	"readonly", "infer", "is", "of", "satisfies", "undefined", "NaN", "Infinity",
}
