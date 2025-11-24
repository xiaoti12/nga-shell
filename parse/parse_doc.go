package parse

import (
	"bytes"
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// PostInfo 楼层信息结构体
type PostInfo struct {
	Floor           int    // 楼层号
	PID             string // 帖子 PID
	Author          string // 作者（预留）
	PostTime        string // 发帖时间
	Content         string // 主要内容
	QuotedContent   string // 引用内容
	QuotedFloor     string // 引用楼层
}

// ParsePosts 解析帖子内容，使用两遍解析法
func ParsePosts(htmlBody []byte) ([]PostInfo, error) {
	log.Println("Parsing post content with two-pass method...")

	// 使用 goquery 创建文档对象
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// 第一遍：构建 PID 到内容的映射
	pidToContent := make(map[string]string)

	doc.Find("table.forumbox.postbox").Each(func(i int, postbox *goquery.Selection) {
		// 提取 PID
		anchor := postbox.Find("a[id*=Anchor]")
		if anchor.Length() == 0 {
			return
		}

		anchorID, exists := anchor.Attr("id")
		if !exists {
			return
		}

		pid := extractPID(anchorID)
		if pid == "" {
			return
		}

		// 提取原始内容（主楼用 p.postcontent.ubbcode，回复用 span.postcontent.ubbcode）
		rawContent := ""

		// 尝试主楼格式
		mainContent := postbox.Find("p.postcontent.ubbcode")
		if mainContent.Length() > 0 {
			rawContent, _ = mainContent.Html()
		} else {
			// 尝试回复格式
			replyContent := postbox.Find("span.postcontent.ubbcode")
			if replyContent.Length() > 0 {
				rawContent, _ = replyContent.Html()
			}
		}

		if rawContent != "" {
			pidToContent[pid] = rawContent
		}
	})

	log.Printf("First pass: built PID map with %d entries", len(pidToContent))

	// 第二遍：解析内容与引用
	var posts []PostInfo
	floor := 1

	doc.Find("table.forumbox.postbox").Each(func(i int, postbox *goquery.Selection) {
		// 提取 PID
		anchor := postbox.Find("a[id*=Anchor]")
		if anchor.Length() == 0 {
			return
		}

		anchorID, exists := anchor.Attr("id")
		if !exists {
			return
		}

		pid := extractPID(anchorID)
		if pid == "" {
			return
		}

		// 提取原始内容
		rawContent := ""

		// 尝试主楼格式
		mainContent := postbox.Find("p.postcontent.ubbcode")
		if mainContent.Length() > 0 {
			rawContent, _ = mainContent.Html()
		} else {
			// 尝试回复格式
			replyContent := postbox.Find("span.postcontent.ubbcode")
			if replyContent.Length() > 0 {
				rawContent, _ = replyContent.Html()
			}
		}

		// 解析引用内容和回复内容
		quotedContent, replyContent, quotedFloor := parseQuotedContent(rawContent, pidToContent)

		// 提取发帖时间
		postTime := ""
		postDateSpan := postbox.Find("span[id^=postdate]")
		if postDateSpan.Length() > 0 {
			postTime = strings.TrimSpace(postDateSpan.Text())
		}

		// 提取作者（预留）
		_ = "" // author - 预留给未来登录功能
		authorLink := postbox.Find("a.author")
		if authorLink.Length() > 0 {
			_ = strings.TrimSpace(authorLink.Text())
		}

		posts = append(posts, PostInfo{
			Floor:         floor,
			PID:           pid,
			Author:        "", // PRD 要求置空
			PostTime:      postTime,
			Content:       cleanUBBCode(replyContent),
			QuotedContent: cleanUBBCode(quotedContent),
			QuotedFloor:   quotedFloor,
		})

		floor++
	})

	log.Printf("Second pass: parsed %d posts", len(posts))
	return posts, nil
}

// extractPID 从 anchor ID 中提取 PID
// 例如：pid12345Anchor -> 12345
func extractPID(anchorID string) string {
	re := regexp.MustCompile(`pid(\d+)Anchor`)
	matches := re.FindStringSubmatch(anchorID)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// parseQuotedContent 解析引用内容和回复内容
// 返回：引用内容、回复内容、引用楼层
func parseQuotedContent(rawContent string, pidToContent map[string]string) (string, string, string) {
	// 尝试提取 [pid=...] 格式的引用
	pidRe := regexp.MustCompile(`\[pid=(\d+)\]`)
	pidMatches := pidRe.FindStringSubmatch(rawContent)

	quotedContent := ""
	quotedFloor := ""

	if len(pidMatches) > 1 {
		quotedPID := pidMatches[1]
		quotedFloor = quotedPID

		// 从 PID 映射中查找原文
		if content, exists := pidToContent[quotedPID]; exists {
			quotedContent = content
		}
	}

	// 尝试提取 [quote]...[/quote] 格式的引用
	quoteRe := regexp.MustCompile(`(?s)\[quote\](.*?)\[/quote\]`)
	quoteMatches := quoteRe.FindStringSubmatch(rawContent)
	if len(quoteMatches) > 1 {
		if quotedContent == "" {
			quotedContent = quoteMatches[1]
		}
		// 移除引用部分，获取回复内容
		rawContent = quoteRe.ReplaceAllString(rawContent, "")
	}

	// 尝试提取 Reply to... 格式
	replyToRe := regexp.MustCompile(`(?s)Reply to [^:]+:(.*?)(?:\n|$)`)
	replyToMatches := replyToRe.FindStringSubmatch(rawContent)
	if len(replyToMatches) > 1 {
		if quotedContent == "" {
			quotedContent = replyToMatches[1]
		}
		// 移除 Reply to 部分
		rawContent = replyToRe.ReplaceAllString(rawContent, "")
	}

	// 移除 [pid=...] 标签
	rawContent = pidRe.ReplaceAllString(rawContent, "")

	return quotedContent, rawContent, quotedFloor
}

// cleanUBBCode 清理 UBB 代码和多余空白
func cleanUBBCode(content string) string {
	if content == "" {
		return ""
	}

	// 移除常见的 UBB 标签
	ubbTags := []string{
		`\[b\]`, `\[/b\]`,
		`\[i\]`, `\[/i\]`,
		`\[u\]`, `\[/u\]`,
		`\[s\]`, `\[/s\]`,
		`\[del\]`, `\[/del\]`,
		`\[color=[^\]]+\]`, `\[/color\]`,
		`\[size=[^\]]+\]`, `\[/size\]`,
		`\[align=[^\]]+\]`, `\[/align\]`,
		`\[url=[^\]]+\]`, `\[/url\]`,
		`\[url\]`, `\[/url\]`,
		`\[img\]`, `\[/img\]`,
		`\[collapse=[^\]]+\]`, `\[/collapse\]`,
		`\[pid=\d+\]`,
		`\[tid=\d+\]`,
	}

	for _, tag := range ubbTags {
		re := regexp.MustCompile(tag)
		content = re.ReplaceAllString(content, "")
	}

	// 移除 HTML 标签
	htmlRe := regexp.MustCompile(`<[^>]+>`)
	content = htmlRe.ReplaceAllString(content, "")

	// 移除 HTML 实体
	content = strings.ReplaceAll(content, "&nbsp;", " ")
	content = strings.ReplaceAll(content, "&lt;", "<")
	content = strings.ReplaceAll(content, "&gt;", ">")
	content = strings.ReplaceAll(content, "&amp;", "&")
	content = strings.ReplaceAll(content, "&quot;", "\"")
	content = strings.ReplaceAll(content, "&#39;", "'")

	// 移除多余的连续空白
	spaceRe := regexp.MustCompile(`\s+`)
	content = spaceRe.ReplaceAllString(content, " ")

	// 移除多余的连续换行
	newlineRe := regexp.MustCompile(`\n{3,}`)
	content = newlineRe.ReplaceAllString(content, "\n\n")

	return strings.TrimSpace(content)
}
