//ff:func feature=react type=util control=sequence
//ff:what layoutComponent — 레이아웃 React 이름(main → MainLayout), 파일 src/layouts/<이름>.tsx
package react

// layoutComponent is the React component (and file) name of a layout.
func layoutComponent(name string) string {
	return pascal(name) + "Layout"
}
