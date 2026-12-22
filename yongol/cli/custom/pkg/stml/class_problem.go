//ff:func feature=stml type=util control=selection
//ff:what classProblem — class 토큰 하나가 컴포넌트 클래스 이름이 아닌 까닭(임의 값, 변형 접두, 형식, 유틸리티), 맞으면 ""
package stml

import "strings"

// classProblem says why tok is not a component class name: an arbitrary
// value ("p-[13px]"), a variant prefix ("hover:…"), another non-identifier
// form, or a Tailwind utility (utilityProblem). "" when tok can name a
// component class of style.css.
func classProblem(tok string) string {
	switch {
	case strings.ContainsAny(tok, "[]"):
		return "an arbitrary value"
	case strings.Contains(tok, ":"):
		return "a variant prefix (hover:, md:, dark:, …)"
	case !kebabRe.MatchString(tok):
		return "not a component class name (lower-case words joined by -)"
	default:
		return utilityProblem(tok)
	}
}
