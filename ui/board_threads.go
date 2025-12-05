package ui

import (
	"fmt"
	"log"
	"nga-shell/config"
	"nga-shell/parse"
	"nga-shell/service"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// CreateBoardThreadsPage 创建板块帖子列表页面
func CreateBoardThreadsPage(navigator *PageNavigator, board config.Board, page int) tview.Primitive {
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
		SetTitle(fmt.Sprintf(" %s - 第 %d 页 ", board.Name, page)).
		SetTitleAlign(tview.AlignCenter)

	// 预创建足够的占位行，确保表格始终有可选择的数据行
	// 这样可以避免初始状态下的选择问题
	placeholderCount := 50 // 增加到50个占位行，提供更好的初始体验
	for i := 0; i < placeholderCount; i++ {
		titleHolderContent := "正在加载..."
		if i >= 1 {
			titleHolderContent = ""
		}
		placeholderCell := tview.NewTableCell(titleHolderContent).
			SetTextColor(tview.Styles.SecondaryTextColor).
			SetExpansion(1).
			SetAlign(tview.AlignLeft)
		authorCell := tview.NewTableCell("-").
			SetTextColor(tview.Styles.SecondaryTextColor).
			SetAlign(tview.AlignCenter)
		timeCell := tview.NewTableCell("--").
			SetTextColor(tview.Styles.SecondaryTextColor).
			SetAlign(tview.AlignCenter)
		repliesCell := tview.NewTableCell("-").
			SetTextColor(tview.Styles.SecondaryTextColor).
			SetAlign(tview.AlignCenter)

		row := i + 1 // 第0行是表头
		table.SetCell(row, 0, placeholderCell)
		table.SetCell(row, 1, authorCell)
		table.SetCell(row, 2, timeCell)
		table.SetCell(row, 3, repliesCell)
	}

	// 存储帖子数据的引用（用于选择时访问）
	var threadsData []parse.ThreadInfo

	// 异步加载数据
	go func() {
		threads, err := service.FetchThreads(board.FID, page)

		navigator.app.QueueUpdateDraw(func() {
			if err != nil {
				log.Printf("Failed to load threads: %v", err)
				// 更新第一个占位行为错误信息
				errorCell := tview.NewTableCell(fmt.Sprintf("加载失败: %v", err)).
					SetTextColor(tview.Styles.SecondaryTextColor).
					SetExpansion(1).
					SetAlign(tview.AlignCenter)
				table.SetCell(1, 0, errorCell)
				return
			}

			// 保存帖子数据供选择回调使用
			threadsData = threads

			// 逐个更新占位行，动态扩展表格以容纳所有数据
			maxRows := len(threads)
			// 如果帖子数量超过当前占位行，动态扩展表格
			if maxRows > placeholderCount {
				// 添加额外的行来容纳所有帖子
				for i := placeholderCount; i < maxRows; i++ {
					emptyCell := tview.NewTableCell("").
						SetSelectable(true)
					authorCell := tview.NewTableCell("").
						SetSelectable(true)
					timeCell := tview.NewTableCell("").
						SetSelectable(true)
					repliesCell := tview.NewTableCell("").
						SetSelectable(true)

					row := i + 1 // 第0行是表头
					table.SetCell(row, 0, emptyCell)
					table.SetCell(row, 1, authorCell)
					table.SetCell(row, 2, timeCell)
					table.SetCell(row, 3, repliesCell)
				}
			}

			// 更新现有行为实际数据
			for row := 0; row < maxRows; row++ {
				thread := threads[row]

				// 标题列 (截断过长标题)
				title := thread.Title
				if len([]rune(title)) > 40 {
					title = string([]rune(title)[:40]) + "..."
				}
				titleCell := tview.NewTableCell(title).
					SetExpansion(1).
					SetAlign(tview.AlignLeft).
					SetSelectable(true)

				// 发帖人列
				author := "N/A"
				if thread.Author != "" {
					author = thread.Author
				}
				authorCell := tview.NewTableCell(author).
					SetAlign(tview.AlignCenter).
					SetSelectable(true)

				// 发帖时间列 (只显示日期部分)
				postTime := thread.PostTime
				if len(postTime) > 10 {
					postTime = postTime[:10] // 只取 YYYY-MM-DD 部分
				}
				timeCell := tview.NewTableCell(postTime).
					SetAlign(tview.AlignCenter).
					SetSelectable(true)

				// 回复数列
				repliesCell := tview.NewTableCell(fmt.Sprintf("%d", thread.Replies)).
					SetAlign(tview.AlignCenter).
					SetSelectable(true)

				// 更新现有行的单元格 (row+1 因为第 0 行是表头)
				table.SetCell(row+1, 0, titleCell)
				table.SetCell(row+1, 1, authorCell)
				table.SetCell(row+1, 2, timeCell)
				table.SetCell(row+1, 3, repliesCell)
			}

			// 只有在帖子数量少于占位行时才清理多余的占位行
			if len(threads) < placeholderCount {
				for row := len(threads) + 1; row <= placeholderCount; row++ {
					emptyCell := tview.NewTableCell("").
						SetTextColor(tview.Styles.SecondaryTextColor).
						SetSelectable(false)
					table.SetCell(row, 0, emptyCell)
					table.SetCell(row, 1, emptyCell)
					table.SetCell(row, 2, emptyCell)
					table.SetCell(row, 3, emptyCell)
				}
			}

			// 数据加载完成后，设置默认选择第一行并重新获取焦点
			if len(threads) > 0 {
				table.Select(1, 0)            // 选择第一行第一列
				navigator.app.SetFocus(table) // 重新设置焦点到表格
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

	// 添加键盘事件处理翻页
	table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyLeft:
			// 上一页
			if page > 1 {
				log.Printf("Navigate to previous page: %d", page-1)
				navigator.Pop() // 先弹出当前页
				navigator.PushDynamic(
					fmt.Sprintf("board_threads_%d_page_%d", board.FID, page-1),
					func() tview.Primitive {
						return CreateBoardThreadsPage(navigator, board, page-1)
					},
				)
			}
			return nil
		case tcell.KeyRight:
			// 下一页
			log.Printf("Navigate to next page: %d", page+1)
			navigator.Pop() // 先弹出当前页
			navigator.PushDynamic(
				fmt.Sprintf("board_threads_%d_page_%d", board.FID, page+1),
				func() tview.Primitive {
					return CreateBoardThreadsPage(navigator, board, page+1)
				},
			)
			return nil
		}
		return event
	})

	// 添加底部操作提示
	footer := "[yellow]操作提示:[-] [↑↓[]选择 | [Enter[]看帖 | [←→[]翻页 | [Backspace[]返回 | [h[]回首页 | [q[]退出"
	return WrapWithFooter(table, footer)
}
