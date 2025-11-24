package service

import (
	"fmt"
	"log"
	"nga-shell/parse"
)

// FetchPosts 获取指定帖子的详细内容
// 参数: tid - 帖子 ID, page - 页码（从1开始）
// 返回: 帖子内容列表和错误信息
func FetchPosts(tid string, page int) ([]parse.PostInfo, error) {
	log.Printf("Fetching posts for thread TID: %s, page: %d", tid, page)

	// 构建帖子详情页面 URL
	url := fmt.Sprintf("https://bbs.nga.cn/read.php?tid=%s&page=%d", tid, page)

	// 获取 HTML 内容
	htmlBody, err := parse.FetchHTML(url)
	if err != nil {
		log.Printf("Failed to fetch HTML for TID %s page %d: %v", tid, page, err)
		return nil, fmt.Errorf("获取页面失败: %w", err)
	}

	// 解析帖子内容
	posts, err := parse.ParsePosts(htmlBody)
	if err != nil {
		log.Printf("Failed to parse posts for TID %s page %d: %v", tid, page, err)
		return nil, fmt.Errorf("解析帖子内容失败: %w", err)
	}

	log.Printf("Successfully fetched %d posts for TID %s page %d", len(posts), tid, page)
	return posts, nil
}
