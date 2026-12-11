//ff:func feature=react type=generator control=selection
//ff:what view.searchHook — useSearchParams 줄(읽기만, 쓰기만, 둘 다에 맞춰 구조 분해)
package react

// searchHook writes the useSearchParams line the view needs ("" = none).
func (v *view) searchHook() string {
	switch {
	case v.useSearch && v.useSetSearch:
		return "  const [searchParams, setSearchParams] = useSearchParams();\n"
	case v.useSearch:
		return "  const [searchParams] = useSearchParams();\n"
	case v.useSetSearch:
		return "  const [, setSearchParams] = useSearchParams();\n"
	}
	return ""
}
