package ui

import (
	"fmt"
	"log"
	"nga-shell/parse"
	"nga-shell/service"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// CreatePostDetailPage 创建帖子详情页面
func CreatePostDetailPage(navigator *PageNavigator, thread parse.ThreadInfo, page int) tview.Primitive {
	textView := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWordWrap(true)

	// 设置边框和标题
	textView.SetBorder(true).
		SetTitle(fmt.Sprintf(" 帖子: %s (第 %d 页) ", thread.Title, page)).
		SetTitleAlign(tview.AlignCenter)

	// 显示加载提示
	textView.SetText("[yellow]正在加载帖子内容...[-]")

	// 异步加载数据
	go func() {
		posts, err := service.FetchPosts(thread.ThreadID, page)

		navigator.app.QueueUpdateDraw(func() {
			if err != nil {
				log.Printf("Failed to load post details: %v", err)
				textView.SetText(fmt.Sprintf("[red]加载失败: %v[-]\n\n按 Backspace 返回", err))
				return
			}

			if len(posts) == 0 {
				textView.SetText("[yellow]该页面没有内容[-]\n\n按 Backspace 返回")
				return
			}

			// 格式化帖子内容
			content := formatPosts(posts)
			textView.SetText(content)

			log.Printf("Loaded %d posts for thread: %s (page %d)", len(posts), thread.Title, page)
		})
	}()

	// 设置输入处理 - 实现翻页功能
	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyLeft:
			// 上一页
			if page > 1 {
				log.Printf("Navigate to previous page: %d", page-1)
				navigator.Pop() // 先弹出当前页
				navigator.PushDynamic(
					fmt.Sprintf("post_detail_%s_page_%d", thread.ThreadID, page-1),
					func() tview.Primitive {
						return CreatePostDetailPage(navigator, thread, page-1)
					},
				)
			}
			return nil
		case tcell.KeyRight:
			// 下一页
			log.Printf("Navigate to next page: %d", page+1)
			navigator.Pop() // 先弹出当前页
			navigator.PushDynamic(
				fmt.Sprintf("post_detail_%s_page_%d", thread.ThreadID, page+1),
				func() tview.Primitive {
					return CreatePostDetailPage(navigator, thread, page+1)
				},
			)
			return nil
		}
		return event
	})

	// 添加底部操作提示
	footer := "[yellow]操作提示:[-] [↑↓[]滚动 | [←→[]翻页 | [Backspace[]返回板块 | [h[]回首页 | [q[]退出"
	return WrapWithFooter(textView, footer)
}

// formatPosts 格式化帖子内容为带颜色的字符串
func formatPosts(posts []parse.PostInfo) string {
	var builder strings.Builder

	for i, post := range posts {
		// 楼层标题
		floorLabel := fmt.Sprintf("[%d楼]", post.Floor)
		if post.Floor == 1 {
			floorLabel = "[楼主]"
		}

		// 楼层标题和发布时间
		builder.WriteString(fmt.Sprintf("[yellow]%s 发布于: %s[-]\n", floorLabel, post.PostTime))

		// 引用内容（如果有）
		if post.QuotedContent != "" {
			quotedText := strings.TrimSpace(post.QuotedContent)
			// 如果引用内容过长，截断
			if len([]rune(quotedText)) > 200 {
				quotedText = string([]rune(quotedText)[:200]) + "..."
			}

			// 引用标题和内容放在同一行
			if post.QuotedFloor != "" {
				builder.WriteString(fmt.Sprintf("[gray]> 引用 %s楼: %s[-]\n\n", post.QuotedFloor, quotedText))
			} else {
				builder.WriteString(fmt.Sprintf("[gray]> 引用: %s[-]\n\n", quotedText))
			}
		}

		// 回复内容
		content := strings.TrimSpace(post.Content)
		if content != "" {
			// 处理多行内容
			contentLines := strings.Split(content, "\n")
			for _, line := range contentLines {
				trimmedLine := strings.TrimSpace(line)
				if trimmedLine != "" {
					builder.WriteString(trimmedLine)
					builder.WriteString("\n")
				}
			}
		} else {
			builder.WriteString("[silver](该楼层无内容)[-]\n")
		}

		// 楼层分隔线（不是最后一个楼层）
		if i < len(posts)-1 {
			builder.WriteString("\n[darkcyan]")
			builder.WriteString(strings.Repeat("-", 65))
			builder.WriteString("[-]\n\n")
		}
	}

	return builder.String()
}
