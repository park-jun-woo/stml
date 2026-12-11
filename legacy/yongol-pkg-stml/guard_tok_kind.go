//ff:type feature=stml type=model
//ff:what guardTokKind — 조건식 토큰 종류
package stml

// guardTokKind is the lexical class of a guard token.
type guardTokKind int

// Guard token kinds.
const (
	tokEOF    guardTokKind = iota
	tokAnd                 // &&
	tokOr                  // ||
	tokNot                 // !
	tokLParen              // (
	tokRParen              // )
	tokDot                 // .
	tokOp                  // = != > < >= <=
	tokIdent               // name, enum literal or number
	tokString              // 'quoted' or "quoted"
)
