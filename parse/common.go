package parse

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"time"

	"github.com/go-resty/resty/v2"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

var (
	client *resty.Client
)

func init() {
	// 创建 cookiejar 用于自动管理 Cookie
	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Fatalf("Failed to create cookie jar: %v", err)
	}

	// 初始化 resty 客户端
	client = resty.New().
		SetCookieJar(jar).
		SetTimeout(30 * time.Second).
		SetRetryCount(3).
		SetRetryWaitTime(2 * time.Second)
}

// FetchHTML 获取指定 URL 的 HTML 内容，处理反爬虫机制
// 实现逻辑严格按照 TDD 文档中的 fetchHTMLWithAntiCrawl 流程
func FetchHTML(url string) ([]byte, error) {
	log.Printf("Fetching URL: %s", url)

	// 第一次请求：使用标准浏览器 User-Agent 和 Headers
	resp, err := client.R().
		SetHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36").
		SetHeader("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8").
		SetHeader("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8").
		Get(url)

	if err != nil {
		log.Printf("First request failed: %v", err)
		return nil, fmt.Errorf("first request failed: %w", err)
	}

	// 处理 403 响应（反爬虫机制）
	if resp.StatusCode() == http.StatusForbidden {
		log.Println("Received 403, attempting to extract guestJs cookie")

		// 从响应体中提取 guestJs Cookie 值
		bodyStr := string(resp.Body())
		re := regexp.MustCompile(`guestJs=([^;'"]+)`)
		matches := re.FindStringSubmatch(bodyStr)

		if len(matches) < 2 {
			return nil, fmt.Errorf("failed to extract guestJs from 403 response")
		}

		guestJs := matches[1]
		log.Printf("Extracted guestJs: %s", guestJs)

		// 生成 0-999 的随机数
		randNum := rand.Intn(1000)

		// 构建新的 URL
		newURL := fmt.Sprintf("%s&rand=%d", url, randNum)
		log.Printf("Retrying with new URL: %s", newURL)

		// 第二次请求：携带 guestJs Cookie
		resp, err = client.R().
			SetHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36").
			SetHeader("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8").
			SetHeader("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8").
			SetHeader("Referer", url).
			SetCookie(&http.Cookie{
				Name:  "guestJs",
				Value: guestJs,
			}).
			Get(newURL)

		if err != nil {
			log.Printf("Second request failed: %v", err)
			return nil, fmt.Errorf("second request failed: %w", err)
		}
	}

	// 检查最终响应状态码
	if resp.StatusCode() != http.StatusOK {
		log.Printf("Unexpected status code: %d", resp.StatusCode())
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode())
	}

	log.Println("Successfully fetched HTML")

	// 将 GBK 编码的响应体转换为 UTF-8
	utf8Body, err := convertGBKToUTF8(resp.Body())
	if err != nil {
		log.Printf("Failed to convert encoding: %v", err)
		return nil, fmt.Errorf("failed to convert encoding: %w", err)
	}

	return utf8Body, nil
}

// convertGBKToUTF8 将 GBK 编码的字节流转换为 UTF-8
func convertGBKToUTF8(gbkData []byte) ([]byte, error) {
	// 使用 transform.Bytes 直接转换 GBK 字节数组
	decoder := simplifiedchinese.GBK.NewDecoder()
	utf8Data, _, err := transform.Bytes(decoder, gbkData)
	if err != nil {
		return nil, err
	}

	return utf8Data, nil
}
