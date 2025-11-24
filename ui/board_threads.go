package ui

import (
	"fmt"
	"log"
	"nga-shell/config"
	"nga-shell/parse"
	"nga-shell/service"

	"github.com/rivo/tview"
)

// CreateBoardThreadsPage 创建板块帖子列表页面
func CreateBoardThreadsPage(navigator *PageNavigator, board config.Board) tview.Primitive {
	table := tview.NewTable().
		SetBorders(false).
		SetSelectable(true, false). // 仅允许行选择
		SetSeparator(tview.Borders.Vertical)

	// 设置表头
	headers := []string{"标题", "发帖人", "发帖时间", "回复"}
	for col, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tview.Styles.SecondaryTextColor).
			SetAlign(tview.AlignCenter).
			SetSelectable(false).
			SetExpansion(0)

		// 标题列自动扩展
		if col == 0 {
			cell.SetExpansion(1)
		}

		table.SetCell(0, col, cell)
	}

	// 固定表头
	table.SetFixed(1, 0)

	// 设置边框和标题
	table.SetBorder(true).
		SetTitle(fmt.Sprintf(" %s - 第 1 页 ", board.Name)).
		SetTitleAlign(tview.AlignCenter)

	// 在表格中显示加载提示
	loadingCell := tview.NewTableCell("正在加载帖子列表...").
		SetAlign(tview.AlignCenter).
		SetExpansion(1)
	table.SetCell(1, 0, loadingCell)

	// 存储帖子数据的引用（用于选择时访问）
	var threadsData []parse.ThreadInfo

	// 异步加载数据
	go func() {
		threads, err := service.FetchThreads(board.FID)

		navigator.app.QueueUpdateDraw(func() {
			if err != nil {
				log.Printf("Failed to load threads: %v", err)
				// 清空加载提示
				table.Clear()
				// 重新设置表头
				headers := []string{"标题", "发帖人", "发帖时间", "回复"}
				for col, header := range headers {
					cell := tview.NewTableCell(header).
						SetTextColor(tview.Styles.SecondaryTextColor).
						SetAlign(tview.AlignCenter).
						SetSelectable(false).
						SetExpansion(0)
					if col == 0 {
						cell.SetExpansion(1)
					}
					table.SetCell(0, col, cell)
				}
				// 显示错误信息
				errorCell := tview.NewTableCell(fmt.Sprintf("加载失败: %v", err)).
					SetAlign(tview.AlignCenter).
					SetExpansion(1).
					SetTextColor(tview.Styles.SecondaryTextColor)
				table.SetCell(1, 0, errorCell)
				return
			}

			// 保存帖子数据供选择回调使用
			threadsData = threads

			// 清空表格(包括加载提示)
			table.Clear()

			// 重新设置表头
			headers := []string{"标题", "发帖人", "发帖时间", "回复"}
			for col, header := range headers {
				cell := tview.NewTableCell(header).
					SetTextColor(tview.Styles.SecondaryTextColor).
					SetAlign(tview.AlignCenter).
					SetSelectable(false).
					SetExpansion(0)
				if col == 0 {
					cell.SetExpansion(1)
				}
				table.SetCell(0, col, cell)
			}

			// 填充数据
			for row, thread := range threads {
				// 标题列 (截断过长标题)
				title := thread.Title
				if len([]rune(title)) > 40 {
					title = string([]rune(title)[:40]) + "..."
				}
				titleCell := tview.NewTableCell(title).
					SetExpansion(1).
					SetAlign(tview.AlignLeft)

				// 发帖人列
				author := "N/A"
				if thread.Author != "" {
					author = thread.Author
				}
				authorCell := tview.NewTableCell(author).
					SetAlign(tview.AlignCenter)

				// 发帖时间列 (只显示日期部分)
				postTime := thread.PostTime
				if len(postTime) > 10 {
					postTime = postTime[:10] // 只取 YYYY-MM-DD 部分
				}
				timeCell := tview.NewTableCell(postTime).
					SetAlign(tview.AlignCenter)

				// 回复数列
				repliesCell := tview.NewTableCell(fmt.Sprintf("%d", thread.Replies)).
					SetAlign(tview.AlignCenter)

				// 添加到表格 (row+1 因为第 0 行是表头)
				table.SetCell(row+1, 0, titleCell)
				table.SetCell(row+1, 1, authorCell)
				table.SetCell(row+1, 2, timeCell)
				table.SetCell(row+1, 3, repliesCell)
			}

			log.Printf("Loaded %d threads for board: %s", len(threads), board.Name)
		})
	}()

	// 设置选择回调 (Enter 键)
	table.SetSelectedFunc(func(row, col int) {
		if row == 0 {
			return // 跳过表头
		}

		// 计算实际索引（row-1 因为第0行是表头）
		index := row - 1
		if index < 0 || index >= len(threadsData) {
			log.Printf("Invalid row index: %d", index)
			return
		}

		// 获取选中的帖子
		thread := threadsData[index]
		log.Printf("Selected thread: %s (TID: %s)", thread.Title, thread.ThreadID)

		// 跳转到帖子详情页面
		navigator.PushDynamic(
			fmt.Sprintf("post_detail_%s", thread.ThreadID),
			func() tview.Primitive {
				return CreatePostDetailPage(navigator, thread, 1)
			},
		)
	})

	// 添加底部操作提示
	footer := "[yellow]操作提示:[-] [↑↓[]选择 | [Enter[]看帖 | [←→[]翻页 | [Backspace[]返回 | [h[]回首页 | [q[]退出"
	return WrapWithFooter(table, footer)
}
