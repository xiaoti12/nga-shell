package service

import (
	"fmt"
	"log"
	"nga-shell/parse"
)

// FetchThreads 获取指定板块的帖子列表
// 参数: fid - 板块 FID, page - 页码
// 返回: 帖子列表和错误信息
func FetchThreads(fid int, page int) ([]parse.ThreadInfo, error) {
	log.Printf("Fetching threads for board FID: %d, page: %d", fid, page)

	// 构建板块列表页面 URL
	url := fmt.Sprintf("https://bbs.nga.cn/thread.php?fid=%d&page=%d", fid, page)

	// 获取 HTML 内容
	htmlBody, err := parse.FetchHTML(url)
	if err != nil {
		log.Printf("Failed to fetch HTML for FID %d: %v", fid, err)
		return nil, fmt.Errorf("获取页面失败: %w", err)
	}

	// 解析帖子列表
	threads, err := parse.ParseThreads(htmlBody)
	if err != nil {
		log.Printf("Failed to parse threads for FID %d: %v", fid, err)
		return nil, fmt.Errorf("解析帖子列表失败: %w", err)
	}

	log.Printf("Successfully fetched %d threads for FID %d", len(threads), fid)
	return threads, nil
}
