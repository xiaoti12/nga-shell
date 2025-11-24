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

	// 第一遍：构建 PID 到内容的映射，以及 PID 到楼层的映射
	pidToContent := make(map[string]string)
	pidToFloor := make(map[string]int)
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

		// 建立 PID 到楼层的映射
		pidToFloor[pid] = floor
		floor++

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
	floor = 1 // 重置楼层计数器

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
		quotedContent, replyContent, quotedFloor := parseQuotedContent(rawContent, pidToContent, pidToFloor)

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

// normalizeWhitespace 标准化空白字符: 将所有连续空白字符替换为单个空格
func normalizeWhitespace(s string) string {
	// 将所有连续的空白字符(空格、制表符、换行符等)替换为单个空格
	re := regexp.MustCompile(`\s+`)
	s = re.ReplaceAllString(s, " ")
	// 去除首尾空格
	return strings.TrimSpace(s)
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

// extractPIDFromContent 从内容中提取被引用的 PID
// 例如：[pid=848393679,45626806,1] -> 848393679
func extractPIDFromContent(content string) string {
	// 匹配 [pid=848393679,45626806,1] 格式,提取第一个数字(pid)
	re := regexp.MustCompile(`\[pid=(\d+),`)
	matches := re.FindStringSubmatch(content)
	if len(matches) >= 2 {
		return matches[1]
	}
	return ""
}

// parseQuotedContent 解析引用内容和回复内容
// 返回：引用内容、回复内容、引用楼层号
func parseQuotedContent(rawContent string, pidToContent map[string]string, pidToFloor map[string]int) (string, string, string) {
	quotedContent := ""
	replyContent := ""
	quotedFloor := ""

	// 首先检查是否包含 [pid=...] 引用
	referencedPID := extractPIDFromContent(rawContent)
	if referencedPID != "" {
		// 从 pidToFloor 映射中获取楼层号
		if floorNum, exists := pidToFloor[referencedPID]; exists {
			quotedFloor = fmt.Sprintf("%d", floorNum)
		}
		// 从映射中获取被引用的原始内容
		if originalContent, exists := pidToContent[referencedPID]; exists {
			quotedContent = cleanUBBCode(originalContent)
		}
	}

	// 解析回复内容
	// 方式1: [quote]...[/quote]格式
	re := regexp.MustCompile(`(?s)\[quote\](.*?)\[/quote\](.*)`)
	matches := re.FindStringSubmatch(rawContent)
	if len(matches) >= 3 {
		replyContent = cleanUBBCode(matches[2])
		return quotedContent, replyContent, quotedFloor
	}

	// 方式2: [b]Reply to ... 格式
	re = regexp.MustCompile(`(?s)\[b\]Reply to.*?\[/b\](.*)`)
	matches = re.FindStringSubmatch(rawContent)
	if len(matches) >= 2 {
		replyContent = cleanUBBCode(matches[1])
		return quotedContent, replyContent, quotedFloor
	}

	// 方式3: 没有引用格式,全部作为回复内容
	replyContent = cleanUBBCode(rawContent)
	return quotedContent, replyContent, quotedFloor
}

// cleanUBBCode 清理 UBB 代码和多余空白
func cleanUBBCode(content string) string {
	if content == "" {
		return ""
	}

	// 替换 <br /> 为空格 (因为后面会统一清理空白字符)
	content = strings.ReplaceAll(content, "<br />", " ")
	content = strings.ReplaceAll(content, "<br/>", " ")
	content = strings.ReplaceAll(content, "<br>", " ")

	// 移除 "Topic" 和 "Reply" 文本 (这些是链接占位符)
	content = strings.ReplaceAll(content, "Topic", "")
	content = strings.ReplaceAll(content, "Reply", "")

	// 移除 UBB 标签: [tid=...]...[/tid] - 保留标签内文本
	re := regexp.MustCompile(`\[tid=\d+\]([^[]*)\[/tid\]`)
	content = re.ReplaceAllString(content, "$1")

	// 移除 UBB 标签: [uid=...]...[/uid] - 保留标签内文本
	re = regexp.MustCompile(`\[uid=\d+\]([^[]*)\[/uid\]`)
	content = re.ReplaceAllString(content, "$1")

	// 移除 UBB 标签: [pid=...]...[/pid] - 保留标签内文本
	re = regexp.MustCompile(`\[pid=[^\]]+\]([^[]*)\[/pid\]`)
	content = re.ReplaceAllString(content, "$1")

	// 移除 [b]...[/b]
	content = strings.ReplaceAll(content, "[b]", "")
	content = strings.ReplaceAll(content, "[/b]", "")

	// 移除 [quote]...[/quote]
	content = strings.ReplaceAll(content, "[quote]", "")
	content = strings.ReplaceAll(content, "[/quote]", "")

	// 移除其他常见 UBB 标签
	content = strings.ReplaceAll(content, "[i]", "")
	content = strings.ReplaceAll(content, "[/i]", "")
	content = strings.ReplaceAll(content, "[u]", "")
	content = strings.ReplaceAll(content, "[/u]", "")
	content = strings.ReplaceAll(content, "[s]", "")
	content = strings.ReplaceAll(content, "[/s]", "")
	content = strings.ReplaceAll(content, "[del]", "")
	content = strings.ReplaceAll(content, "[/del]", "")

	// 移除带参数的 UBB 标签
	re = regexp.MustCompile(`\[color=[^\]]+\]`)
	content = re.ReplaceAllString(content, "")
	content = strings.ReplaceAll(content, "[/color]", "")

	re = regexp.MustCompile(`\[size=[^\]]+\]`)
	content = re.ReplaceAllString(content, "")
	content = strings.ReplaceAll(content, "[/size]", "")

	re = regexp.MustCompile(`\[align=[^\]]+\]`)
	content = re.ReplaceAllString(content, "")
	content = strings.ReplaceAll(content, "[/align]", "")

	re = regexp.MustCompile(`\[url=[^\]]+\]`)
	content = re.ReplaceAllString(content, "")
	content = strings.ReplaceAll(content, "[url]", "")
	content = strings.ReplaceAll(content, "[/url]", "")

	content = strings.ReplaceAll(content, "[img]", "")
	content = strings.ReplaceAll(content, "[/img]", "")

	re = regexp.MustCompile(`\[collapse=[^\]]+\]`)
	content = re.ReplaceAllString(content, "")
	content = strings.ReplaceAll(content, "[/collapse]", "")

	// 移除 "Post by ... :" 和 "Reply to" 这样的格式
	re = regexp.MustCompile(`(Post by|Reply to)\s+[^:)]+[:\)]?\s*`)
	content = re.ReplaceAllString(content, "")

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

	// 标准化所有空白字符
	content = normalizeWhitespace(content)

	return content
}
