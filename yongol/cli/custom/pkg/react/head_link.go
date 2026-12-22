//ff:type feature=react type=model
//ff:what HeadLink — index.html <head>의 <link> 하나(rel, href, type, sizes)
package react

// HeadLink is one <link> tag of Head.Icons. Type and Sizes are left out of
// the tag when empty.
type HeadLink struct {
	Rel   string // icon, apple-touch-icon …
	Href  string
	Type  string // MIME type, e.g. image/x-icon; "" = none
	Sizes string // e.g. 16x16 32x32 48x48; "" = none
}
