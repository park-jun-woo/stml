//ff:func feature=react type=generator control=sequence
//ff:what menuFields — MenuSource 선택 필드들(href, icon, access, roles — 비면 뺀다)
package react

// menuFields writes the optional MenuSource members that are set.
func menuFields(href, icon, access string, roles []string) []string {
	var out []string
	if href != "" {
		out = append(out, "href: "+jsString(href))
	}
	if icon != "" {
		out = append(out, "icon: "+jsString(icon))
	}
	if access != "" && access != "public" {
		out = append(out, "access: "+jsString(access))
	}
	if len(roles) > 0 {
		out = append(out, "roles: "+quoteList(roles))
	}
	return out
}
