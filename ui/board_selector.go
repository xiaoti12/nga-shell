package ui

import (
	"fmt"
	"log"
	"nga-shell/config"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// quickBoardData 存储快捷板块的数据和收藏状态
type quickBoardData struct {
	board      config.Board
	isFavorite bool
}

// categoryRowData 存储分类行的数据
type categoryRowData struct {
	category    *config.Category // 分类信息
	quickBoards []quickBoardData // 前3个快捷板块（含收藏状态）
	columnIndex int              // 当前行内位置 (0=分类名, 1-3=板块)
}

// CreateBoardSelectorPage 创建板块选择页面（一级板块选择页）
func CreateBoardSelectorPage(navigator *PageNavigator) tview.Primitive {
	// 使用 TextView 而不是 Table，便于自定义渲染和输入处理
	textView := tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true).
		SetWrap(false)

	// 存储所有分类行数据
	var categoryRows []categoryRowData
	var currentRow int = 0

	// 渲染函数：根据当前状态重新绘制内容
	renderContent := func() {
		if len(categoryRows) == 0 {
			return
		}

		var content string
		content += "[yellow::b]  一级板块 - 选择分类或快捷板块\n\n[-:-:-]"

		for i, rowData := range categoryRows {
			isCurrentRow := (i == currentRow)
			prefix := "  "
			if isCurrentRow {
				prefix = "> "
			}

			// 构建行内容
			line := prefix

			// 分类名
			if isCurrentRow && rowData.columnIndex == 0 {
				line += fmt.Sprintf("[::r]%s:[-:-:-]   ", rowData.category.Name)
			} else {
				line += fmt.Sprintf("%s:   ", rowData.category.Name)
			}

			// 最多3个快捷板块（显示收藏状态）
			for j, quickBoard := range rowData.quickBoards {
				checkbox := "[ ]"
				if quickBoard.isFavorite {
					checkbox = "[*]"
				}

				if isCurrentRow && rowData.columnIndex == j+1 {
					line += fmt.Sprintf("[::r]%s%s[-:-:-] ", checkbox, quickBoard.board.Name)
				} else {
					line += fmt.Sprintf("%s%s ", checkbox, quickBoard.board.Name)
				}
			}

			// 如果板块数量超过3个，显示省略号
			if len(rowData.category.Boards) > 3 {
				line += "..."
			}

			content += line + "\n"
		}

		textView.SetText(content)
	}

	// 异步加载板块数据
	go func() {
		boardsData, err := config.LoadBoards()
		if err != nil {
			navigator.app.QueueUpdateDraw(func() {
				log.Printf("Failed to load boards: %v", err)
				textView.SetText(fmt.Sprintf("[red]⚠️  加载板块列表失败: %v[-]", err))
				navigator.ShowErrorModal("加载失败", fmt.Sprintf("无法加载板块列表：%v", err))
			})
			return
		}

		// 加载收藏列表
		favoriteFIDs, err := config.LoadFavorites()
		if err != nil {
			log.Printf("Failed to load favorites: %v", err)
			favoriteFIDs = []int{} // 使用空列表继续
		}

		// 构建 FID 查找表
		favoriteMap := make(map[int]bool)
		for _, fid := range favoriteFIDs {
			favoriteMap[fid] = true
		}

		navigator.app.QueueUpdateDraw(func() {
			// 构建分类行数据
			for _, category := range boardsData.Categories {
				categoryCopy := category
				quickBoards := []quickBoardData{}

				// 取前3个板块作为快捷入口
				maxQuick := 3
				if len(category.Boards) < maxQuick {
					maxQuick = len(category.Boards)
				}
				for i := 0; i < maxQuick; i++ {
					board := category.Boards[i]
					quickBoards = append(quickBoards, quickBoardData{
						board:      board,
						isFavorite: favoriteMap[board.FID],
					})
				}

				categoryRows = append(categoryRows, categoryRowData{
					category:    &categoryCopy,
					quickBoards: quickBoards,
					columnIndex: 0, // 初始位置在分类名
				})
			}

			renderContent()
			log.Printf("Loaded %d categories with favorites", len(categoryRows))
		})
	}()

	// 设置边框和标题
	textView.SetBorder(true).
		SetTitle(" 添加收藏 - 一级板块 ").
		SetTitleAlign(tview.AlignCenter)

	// 创建容器并设置输入捕获
	container := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(textView, 0, 1, true)

	// 自定义输入处理
	container.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if len(categoryRows) == 0 {
			return event
		}

		switch event.Key() {
		case tcell.KeyUp:
			// 上移一行
			if currentRow > 0 {
				currentRow--
				renderContent()
			}
			return nil

		case tcell.KeyDown:
			// 下移一行
			if currentRow < len(categoryRows)-1 {
				currentRow++
				renderContent()
			}
			return nil

		case tcell.KeyLeft:
			// 行内左移
			if categoryRows[currentRow].columnIndex > 0 {
				categoryRows[currentRow].columnIndex--
				renderContent()
			}
			return nil

		case tcell.KeyRight:
			// 行内右移
			maxCol := len(categoryRows[currentRow].quickBoards)
			if categoryRows[currentRow].columnIndex < maxCol {
				categoryRows[currentRow].columnIndex++
				renderContent()
			}
			return nil

		case tcell.KeyEnter:
			// 确认选择
			rowData := &categoryRows[currentRow]
			if rowData.columnIndex == 0 {
				// 选中了分类名，跳转到分类详情页
				log.Printf("Selected category: %s", rowData.category.Name)
				category := rowData.category
				navigator.PushDynamic("category_detail", func() tview.Primitive {
					return CreateCategoryDetailPage(navigator, category)
				})
			} else {
				// 选中了快捷板块，切换收藏状态
				boardIndex := rowData.columnIndex - 1
				if boardIndex < len(rowData.quickBoards) {
					quickBoard := &rowData.quickBoards[boardIndex]
					var err error

					if quickBoard.isFavorite {
						// 取消收藏
						err = config.RemoveFavorite(quickBoard.board.FID)
						if err != nil {
							log.Printf("Failed to remove favorite: %v", err)
							navigator.ShowErrorModal("操作失败", fmt.Sprintf("取消收藏失败：%v", err))
							return nil
						}
						quickBoard.isFavorite = false
						log.Printf("Removed favorite: %s (FID: %d)", quickBoard.board.Name, quickBoard.board.FID)
					} else {
						// 添加收藏
						err = config.AddFavorite(quickBoard.board.FID)
						if err != nil {
							log.Printf("Failed to add favorite: %v", err)
							navigator.ShowErrorModal("操作失败", fmt.Sprintf("添加收藏失败：%v", err))
							return nil
						}
						quickBoard.isFavorite = true
						log.Printf("Added favorite: %s (FID: %d)", quickBoard.board.Name, quickBoard.board.FID)
					}

					// 重新渲染显示
					renderContent()
				}
			}
			return nil
		}

		return event
	})

	// 添加底部操作提示
	footer := "[yellow]操作提示:[-] [↑↓[]换行 | [←→[]行内选择 | [Enter[]切换收藏/进入分类 | [Backspace[]返回 | [h[]回首页"
	return WrapWithFooter(container, footer)
}
