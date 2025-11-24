package parse

import (
	"bytes"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// ThreadInfo 帖子信息结构体
type ThreadInfo struct {
	Title       string // 帖子标题
	Link        string // 帖子链接
	Author      string // 作者（预留，当前版本置空）
	PostTime    string // 发帖时间
	Replies     int    // 回复数
	ThreadID    string // 帖子 ID
	LastReply   string // 最后回复（预留，当前版本置空）
}

// ParseThreads 解析板块帖子列表
func ParseThreads(htmlBody []byte) ([]ThreadInfo, error) {
	log.Println("Parsing thread list...")

	// 使用 goquery 创建文档对象
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var threads []ThreadInfo

	// 遍历所有 tbody，每个 tbody 代表一个帖子
	doc.Find("tbody").Each(func(i int, tbody *goquery.Selection) {
		// 提取标题和链接
		topicLink := tbody.Find("a.topic")
		if topicLink.Length() == 0 {
			return // 跳过没有标题的项
		}

		title := strings.TrimSpace(topicLink.Text())
		link, exists := topicLink.Attr("href")
		if !exists {
			return
		}

		// 清洗标题
		title = cleanTitle(title)

		// 提取帖子 ID（从链接中提取）
		threadID := extractThreadID(link)

		// 提取作者（当前版本置空，但保留解析逻辑）
		_ = "" // author - 预留给未来登录功能
		authorLink := tbody.Find("a.author")
		if authorLink.Length() > 0 {
			_ = strings.TrimSpace(authorLink.Text())
		}

		// 提取发帖时间
		postTime := ""
		postDateSpan := tbody.Find("span.silver.postdate")
		if postDateSpan.Length() > 0 {
			postTime = formatTimestamp(strings.TrimSpace(postDateSpan.Text()))
		}

		// 提取回复数
		replies := 0
		repliesLink := tbody.Find("a.replies")
		if repliesLink.Length() > 0 {
			repliesStr := strings.TrimSpace(repliesLink.Text())
			replies, _ = strconv.Atoi(repliesStr)
		}

		// 构建完整链接（如果是相对路径）
		if !strings.HasPrefix(link, "http") {
			link = "https://bbs.nga.cn" + link
		}

		threads = append(threads, ThreadInfo{
			Title:     title,
			Link:      link,
			Author:    "", // PRD 要求置空
			PostTime:  postTime,
			Replies:   replies,
			ThreadID:  threadID,
			LastReply: "N/A", // PRD 要求填充 N/A
		})
	})

	log.Printf("Parsed %d threads", len(threads))
	return threads, nil
}

// cleanTitle 清洗标题，移除多余的空白和特殊字符
func cleanTitle(title string) string {
	// 移除前后空白
	title = strings.TrimSpace(title)

	// 移除多余的连续空白
	re := regexp.MustCompile(`\s+`)
	title = re.ReplaceAllString(title, " ")

	// 移除一些特殊的 HTML 实体或字符
	title = strings.ReplaceAll(title, "&nbsp;", " ")
	title = strings.ReplaceAll(title, "\u00a0", " ")

	return strings.TrimSpace(title)
}

// formatTimestamp 格式化时间戳
// NGA 的时间格式可能是时间戳（秒）或已格式化的字符串
func formatTimestamp(timeStr string) string {
	// 如果已经是格式化的时间字符串，直接返回
	if strings.Contains(timeStr, "-") || strings.Contains(timeStr, "/") {
		return timeStr
	}

	// 尝试解析为时间戳
	timestamp, err := strconv.ParseInt(timeStr, 10, 64)
	if err != nil {
		// 解析失败，返回原字符串
		return timeStr
	}

	// 转换为时间对象
	t := time.Unix(timestamp, 0)

	// 格式化为 YYYY-MM-DD HH:MM:SS
	return t.Format("2006-01-02 15:04:05")
}

// extractThreadID 从链接中提取帖子 ID
// 例如：https://bbs.nga.cn/read.php?tid=12345 -> 12345
func extractThreadID(link string) string {
	re := regexp.MustCompile(`tid=(\d+)`)
	matches := re.FindStringSubmatch(link)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}
