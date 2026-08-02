// Package markdown 负责 Markdown 渲染与 XSS 清洗。
package markdown

import (
	"regexp"
	"strings"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	"github.com/microcosm-cc/bluemonday"
)

var (
	mdRenderer = html.NewRenderer(html.RendererOptions{
		Flags: html.CommonFlags | html.HrefTargetBlank,
	})

	// sanitizer 白名单策略：允许常见格式化/链接/图片/代码块，禁止 script/事件属性等。
	sanitizer = bluemonday.UGCPolicy()
)

func init() {
	// 允许安全的目标链接（_blank）
	sanitizer.AllowAttrs("target", "rel").OnElements("a")
	// 代码高亮所需的 class 允许保留
	sanitizer.AllowAttrs("class").OnElements("code", "pre", "span")
}

// imageURLLine 匹配整行只有一个图片直链的情况（常见图床分享格式）。
var imageURLLine = regexp.MustCompile(`(?i)^(https?://\S+\.(?:png|jpe?g|gif|webp|avif|bmp|svg))(\?\S*)?$`)

// fenceLine 匹配围栏代码块定界行（``` 或 ~~~）。
var fenceLine = regexp.MustCompile("^\\s*(```|~~~)")

// embedBareImageURLs 将独立成行的图床直链转换为 Markdown 图片语法，
// 使粘贴图床 URL 即可直接显示图片；围栏代码块内的内容保持原样。
func embedBareImageURLs(md string) string {
	lines := strings.Split(md, "\n")
	inFence := false
	for i, line := range lines {
		if fenceLine.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if m := imageURLLine.FindStringSubmatch(trimmed); m != nil {
			lines[i] = "![](" + trimmed + ")"
		}
	}
	return strings.Join(lines, "\n")
}

// RenderToHTML 将 Markdown 渲染为已清洗的 HTML（存储与展示用）。
// 注意：gomarkdown 要求每次 Parse 使用新建的 Parser。
func RenderToHTML(md string) string {
	if md == "" {
		return ""
	}
	md = embedBareImageURLs(md)
	p := parser.NewWithExtensions(
		parser.CommonExtensions |
			parser.AutoHeadingIDs |
			parser.Autolink |
			parser.Strikethrough |
			parser.Tables |
			parser.FencedCode |
			parser.NoIntraEmphasis,
	)
	rendered := markdown.ToHTML([]byte(md), p, mdRenderer)
	return string(sanitizer.SanitizeBytes(rendered))
}
