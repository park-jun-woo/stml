//ff:func feature=react type=util control=sequence
//ff:what pageComponent — 페이지 React 이름(post-detail → PostDetailPage), 파일 src/pages/<이름>.tsx
package react

// pageComponent is the React component (and file) name of a page.
func pageComponent(name string) string {
	return pascal(name) + "Page"
}
