package ui

import (
	"fmt"
	"log"
	"nga-shell/config"

	"github.com/rivo/tview"
)

// boardItemData 存储板块项的数据
type boardItemData struct {
	board      config.Board
	isFavorite bool
}

// CreateCategoryDetailPage 创建分类详情页面
func CreateCategoryDetailPage(navigator *PageNavigator, category *config.Category) tview.Primitive {
	list := tview.NewList().
		ShowSecondaryText(false).
		SetHighlightFullLine(true)

	// 存储所有板块数据
	var boardItems []boardItemData

	// 异步加载板块和收藏状态
	go func() {
		// 获取收藏的 FID 列表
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
			// 构建板块列表
			for _, board := range category.Boards {
				boardCopy := board
				isFavorite := favoriteMap[board.FID]

				boardItems = append(boardItems, boardItemData{
					board:      boardCopy,
					isFavorite: isFavorite,
				})

				// 添加到列表
				checkbox := "[ ]"
				if isFavorite {
					checkbox = "[*]"
				}

				list.AddItem(
					fmt.Sprintf("%s %s", checkbox, boardCopy.Name),
					"",
					0,
					nil, // 选择回调在下面统一处理
				)
			}

			log.Printf("Loaded %d boards for category: %s", len(boardItems), category.Name)
		})
	}()

	// 设置选择回调
	list.SetSelectedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		if index < 0 || index >= len(boardItems) {
			return
		}

		// 切换收藏状态
		boardItem := &boardItems[index]
		var err error

		if boardItem.isFavorite {
			// 取消收藏
			err = config.RemoveFavorite(boardItem.board.FID)
			if err != nil {
				log.Printf("Failed to remove favorite: %v", err)
				navigator.ShowErrorModal("操作失败", fmt.Sprintf("取消收藏失败：%v", err))
				return
			}
			boardItem.isFavorite = false
			log.Printf("Removed favorite: %s (FID: %d)", boardItem.board.Name, boardItem.board.FID)
		} else {
			// 添加收藏
			err = config.AddFavorite(boardItem.board.FID)
			if err != nil {
				log.Printf("Failed to add favorite: %v", err)
				navigator.ShowErrorModal("操作失败", fmt.Sprintf("添加收藏失败：%v", err))
				return
			}
			boardItem.isFavorite = true
			log.Printf("Added favorite: %s (FID: %d)", boardItem.board.Name, boardItem.board.FID)
		}

		// 更新列表项显示
		checkbox := "[ ]"
		if boardItem.isFavorite {
			checkbox = "[*]"
		}
		list.SetItemText(index, fmt.Sprintf("%s %s", checkbox, boardItem.board.Name), "")
	})

	// 设置边框和标题
	list.SetBorder(true).
		SetTitle(fmt.Sprintf(" 添加收藏 - %s ", category.Name)).
		SetTitleAlign(tview.AlignCenter)

	// 添加底部操作提示
	footer := "[yellow]操作提示:[-] [↑↓[]选择 | [Enter[]切换收藏 | [Backspace[]返回 | [h[]回首页"
	return WrapWithFooter(list, footer)
}
