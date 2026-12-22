//ff:func feature=react type=util control=iteration dimension=1
//ff:what isIdent — TS 식별자로 그대로 쓸 수 있는 ASCII 이름인가
package react

// isIdent reports whether s is an ASCII identifier ([A-Za-z_$][A-Za-z0-9_$]*).
func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		letter := r == '_' || r == '$' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		digit := r >= '0' && r <= '9'
		if !letter && !(digit && i > 0) {
			return false
		}
	}
	return true
}
