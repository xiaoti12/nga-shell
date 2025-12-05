package ui

import (
	"fmt"
	"log"
	"nga-shell/config"

	"github.com/rivo/tview"
)

// CreateHomePage 创建首页
func CreateHomePage(navigator *PageNavigator) tview.Primitive {
	list := tview.NewList().
		ShowSecondaryText(false).
		SetHighlightFullLine(true)

	// 加载收藏板块
	favoriteBoards, err := config.GetFavoriteBoards()
	if err != nil {
		log.Printf("Failed to load favorite boards: %v", err)
		// 显示错误提示
		list.AddItem("⚠️  加载收藏板块失败", "", 0, func() {
			// 点击显示错误详情
			log.Printf("Error details: %v", err)
		})
		list.AddItem("", "", 0, nil) // 空行
		list.AddItem("💡 请检查 config/favorites.json 配置文件", "", 0, nil)
	} else if len(favoriteBoards) == 0 {
		// 空状态提示
		list.AddItem("暂无收藏板块", "", 0, nil)
		list.AddItem("", "", 0, nil) // 空行
		list.AddItem("💡 按 [+] 或选择下面的选项开始浏览", "", 0, nil)
	} else {
		// 添加收藏板块列表
		for i, board := range favoriteBoards {
			// 创建局部变量避免闭包问题
			boardCopy := board
			// 使用数字快捷键 (1-9)
			var shortcut rune
			if i < 9 {
				shortcut = rune('1' + i)
			} else {
				shortcut = 0 // 超过9个不设置快捷键
			}

			list.AddItem(
				fmt.Sprintf("[%d] %s", boardCopy.FID, boardCopy.Name),
				"",
				shortcut,
				func() {
					// 跳转到板块帖子列表页面
					log.Printf("Opening board: %s (FID: %d)", boardCopy.Name, boardCopy.FID)
					navigator.PushDynamic(
						fmt.Sprintf("board_threads_%d", boardCopy.FID),
						func() tview.Primitive {
							return CreateBoardThreadsPage(navigator, boardCopy, 1)
						},
					)
				},
			)
		}

		// 添加分隔线
		list.AddItem("", "", 0, nil)
		list.AddItem("─────────────────────────", "", 0, nil)
	}

	// 添加"浏览全部板块"选项
	list.AddItem("[+] 浏览全部板块", "", '+', func() {
		// 跳转到板块选择页面
		log.Println("Opening board selector")
		// navigator.Push("board_selector")
		navigator.Push("board_selector")
	})

	// 设置标题和边框
	list.SetBorder(true).
		SetTitle(" NGA Shell - 首页 ").
		SetTitleAlign(tview.AlignCenter)

	// 添加底部操作提示
	footer := "[yellow]操作提示:[-] [Enter[]选择 | [+[]浏览板块 | [q[]退出 | [h[]首页 | [Backspace[]返回"
	return WrapWithFooter(list, footer)
}
