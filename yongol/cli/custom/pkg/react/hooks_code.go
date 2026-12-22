//ff:func feature=react type=generator control=iteration dimension=1
//ff:what view.hooksCode — fetch·action 훅 줄들(읽는 응답 키 순서대로)
package react

import "strings"

// hooksCode writes the useQuery and useMutation blocks in dependency order.
func (v *view) hooksCode() (string, error) {
	order, err := v.hookOrder()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, el := range order {
		code, err := v.hookCode(el)
		if err != nil {
			return "", err
		}
		b.WriteString(code)
	}
	return b.String(), nil
}
