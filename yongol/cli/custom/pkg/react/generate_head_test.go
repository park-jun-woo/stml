//ff:func feature=react type=test control=iteration dimension=1
//ff:what TestGenerateHead — Head가 비면 index.html head에 title·og:title(Name)만, 채우면 title·설명·아이콘·매니페스트·og·twitter 태그를 이 순서로(속성 값은 HTML 이스케이프)
package react

import (
	"strings"
	"testing"
)

func TestGenerateHead(t *testing.T) {
	in := sampleInput(t)
	files, err := Generate(in)
	if err != nil {
		t.Fatal(err)
	}
	bare := string(files["index.html"])
	if !strings.Contains(bare, "<title>"+in.Name+"</title>\n    <meta property=\"og:title\" content=\""+in.Name+"\" />\n  </head>") {
		t.Errorf("zero Head:\n%s", bare)
	}
	in.Head = Head{
		Title:       `Tom & "Jerry"`,
		Description: "a <b> site",
		Icons: []HeadLink{
			{Rel: "icon", Href: "/favicon.ico", Sizes: "16x16 32x32 48x48"},
			{Rel: "apple-touch-icon", Href: "/apple-touch-icon.png"},
		},
		Manifest: "/site.webmanifest",
		Image:    &HeadImage{URL: "/og-image.png", Width: 1200, Height: 630},
	}
	if files, err = Generate(in); err != nil {
		t.Fatal(err)
	}
	want := `    <title>Tom &amp; &#34;Jerry&#34;</title>
    <meta name="description" content="a &lt;b&gt; site" />
    <link rel="icon" href="/favicon.ico" sizes="16x16 32x32 48x48" />
    <link rel="apple-touch-icon" href="/apple-touch-icon.png" />
    <link rel="manifest" href="/site.webmanifest" />
    <meta property="og:title" content="Tom &amp; &#34;Jerry&#34;" />
    <meta property="og:description" content="a &lt;b&gt; site" />
    <meta property="og:image" content="/og-image.png" />
    <meta property="og:image:width" content="1200" />
    <meta property="og:image:height" content="630" />
    <meta name="twitter:card" content="summary_large_image" />
  </head>`
	if got := string(files["index.html"]); !strings.Contains(got, want) {
		t.Errorf("index.html:\n%s\nwant:\n%s", got, want)
	}
}
