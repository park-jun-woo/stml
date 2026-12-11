//ff:type feature=stml type=model
//ff:what 프런트 폴더 안 고정 경로(사이트맵, 레이아웃 폴더, 컴포넌트 폴더)
package stml

// Fixed paths inside a frontend directory.
const (
	SitemapFile   = "sitemap.html" // the site tree, beside the pages
	LayoutsDir    = "layouts"      // layout files
	ComponentsDir = "components"   // component contracts (*.yaml) and implementations (*.tsx)
)
