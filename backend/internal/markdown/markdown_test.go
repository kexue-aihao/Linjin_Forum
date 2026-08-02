package markdown

import (
	"strings"
	"testing"
)

func TestRenderToHTML(t *testing.T) {
	md := "# Title\n\nSome **bold** and `code`.\n\n- item1\n- item2"
	html := RenderToHTML(md)
	if !strings.Contains(html, "<h1") {
		t.Errorf("应渲染标题，got: %s", html)
	}
	if !strings.Contains(html, "<strong>bold</strong>") {
		t.Errorf("应渲染加粗，got: %s", html)
	}
	if !strings.Contains(html, "<ul>") {
		t.Errorf("应渲染列表，got: %s", html)
	}
}

func TestSanitizeXSS(t *testing.T) {
	md := "<script>alert(1)</script>\n\n<img src=x onerror=alert(1)>\n\n[link](javascript:alert(1))"
	html := RenderToHTML(md)
	if strings.Contains(html, "<script") {
		t.Errorf("script 标签必须被移除，got: %s", html)
	}
	if strings.Contains(html, "onerror") {
		t.Errorf("事件属性必须被移除，got: %s", html)
	}
	if strings.Contains(html, "javascript:") {
		t.Errorf("javascript: 链接必须被移除，got: %s", html)
	}
}

func TestRenderEmpty(t *testing.T) {
	if got := RenderToHTML(""); got != "" {
		t.Errorf("空输入应返回空串，got: %q", got)
	}
}

func TestMarkdownImageSyntax(t *testing.T) {
	html := RenderToHTML("看图：\n\n![示例](https://img.example.com/a/b.png)")
	if !strings.Contains(html, "<img") || !strings.Contains(html, `src="https://img.example.com/a/b.png"`) {
		t.Errorf("Markdown 图片语法应渲染为 img，got: %s", html)
	}
}

func TestBareImageURLEmbedded(t *testing.T) {
	cases := []string{
		"https://i.imgur.com/AbCd123.jpg",
		"https://img.example.com/x.PNG",
		"https://cdn.example.com/pic.webp?width=800&sig=xyz",
	}
	for _, url := range cases {
		html := RenderToHTML("前文\n\n" + url + "\n\n后文")
		if !strings.Contains(html, "<img") {
			t.Errorf("图床直链 %s 应自动嵌入为图片，got: %s", url, html)
		}
	}
}

func TestBareImageURLNotEmbedded(t *testing.T) {
	// 非独立成行 / 非图片后缀 / 代码块内：保持链接或原文
	inline := RenderToHTML("行内提到 https://a.com/x.png 不转换")
	if strings.Contains(inline, "<img") {
		t.Errorf("行内 URL 不应转图片，got: %s", inline)
	}
	page := RenderToHTML("https://example.com/page")
	if strings.Contains(page, "<img") {
		t.Errorf("非图片链接不应转图片，got: %s", page)
	}
	fenced := RenderToHTML("```\nhttps://a.com/x.png\n```")
	if strings.Contains(fenced, "<img") {
		t.Errorf("代码块内 URL 不应转图片，got: %s", fenced)
	}
}

func TestImageXSSSanitized(t *testing.T) {
	html := RenderToHTML(`![x](javascript:alert(1))`)
	if strings.Contains(html, "javascript:") {
		t.Errorf("javascript: 图片链接必须被清洗，got: %s", html)
	}
}
