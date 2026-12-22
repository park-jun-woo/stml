//ff:type feature=react type=model
//ff:what Head — index.html <head>에 넣는 문서 정보(제목, 설명, 아이콘 링크, 웹 앱 매니페스트, 링크 미리보기 이미지)
package react

// Head is what the generated index.html says about the site in <head>.
// The caller (yongol) fills it from manifest.yaml metadata and puts the
// files it links to in the app's public/ folder itself; Generate only
// writes the tags. The zero Head gives <title> (Name) and og:title only.
type Head struct {
	Title       string     // <title> and og:title; "" = Name
	Description string     // <meta name="description"> and og:description; "" = none
	Icons       []HeadLink // <link> tags in this order (icon, apple-touch-icon …)
	Manifest    string     // href of the web app manifest (<link rel="manifest">); "" = none
	Image       *HeadImage // og:image with its size and twitter:card summary_large_image; nil = none
}
