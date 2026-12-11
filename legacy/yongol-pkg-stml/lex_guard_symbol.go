//ff:func feature=stml type=parser control=selection
//ff:what lexGuardSymbol — 연산자·괄호·점 토큰 하나를 읽는다(& | 하나만, ==는 오류)
package stml

// lexGuardSymbol reads an operator, parenthesis or dot starting at i.
func lexGuardSymbol(s string, i int) (guardToken, int, error) {
	two := ""
	if i+2 <= len(s) {
		two = s[i : i+2]
	}
	switch {
	case two == "&&":
		return guardToken{kind: tokAnd, text: two, off: i}, i + 2, nil
	case two == "||":
		return guardToken{kind: tokOr, text: two, off: i}, i + 2, nil
	case two == "!=" || two == ">=" || two == "<=":
		return guardToken{kind: tokOp, text: two, off: i}, i + 2, nil
	case two == "==":
		return guardToken{}, 0, &guardError{off: i, msg: "equality is a single = (status=draft)"}
	case s[i] == '&' || s[i] == '|':
		return guardToken{}, 0, &guardError{off: i, msg: "use && and || for logic"}
	case s[i] == '!':
		return guardToken{kind: tokNot, text: "!", off: i}, i + 1, nil
	case s[i] == '(':
		return guardToken{kind: tokLParen, text: "(", off: i}, i + 1, nil
	case s[i] == ')':
		return guardToken{kind: tokRParen, text: ")", off: i}, i + 1, nil
	case s[i] == '.':
		return guardToken{kind: tokDot, text: ".", off: i}, i + 1, nil
	default:
		return guardToken{kind: tokOp, text: s[i : i+1], off: i}, i + 1, nil
	}
}
