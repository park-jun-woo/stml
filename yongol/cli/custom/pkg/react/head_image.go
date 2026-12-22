//ff:type feature=react type=model
//ff:what HeadImage — 링크 미리보기 이미지(og:image 주소와 픽셀 크기)
package react

// HeadImage is the link preview image of Head: og:image (as given, a
// site-relative path or an absolute URL), og:image:width and
// og:image:height.
type HeadImage struct {
	URL           string
	Width, Height int
}
