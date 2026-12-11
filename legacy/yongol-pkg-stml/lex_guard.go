//ff:func feature=stml type=parser control=iteration dimension=1
//ff:what lexGuard — 조건식 글자를 토큰 목록으로 나눈다(끝에 EOF)
package stml

// lexGuard splits a guard into tokens, each with its byte offset, ending
// with an EOF token. Any character outside the guard lexicon is an error.
func lexGuard(s string) ([]guardToken, error) {
	var toks []guardToken
	for i := 0; i < len(s); {
		tok, next, err := lexGuardStep(s, i)
		if err != nil {
			return nil, err
		}
		if tok.kind != tokEOF {
			toks = append(toks, tok)
		}
		i = next
	}
	return append(toks, guardToken{kind: tokEOF, off: len(s)}), nil
}
