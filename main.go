package main

import (
	"log"
	"nga-shell/config"
	"nga-shell/ui"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func main() {
	// 初始化日志文件
	logFile, err := os.OpenFile("nga-shell.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close()

	// 将日志输出重定向到文件（因为 tview 接管了标准输出）
	log.SetOutput(logFile)
	log.Println("========== NGA Shell Started ==========")

	// 预加载板块数据
	log.Println("Loading boards data...")
	if _, err := config.LoadBoards(); err != nil {
		log.Fatalf("Failed to load boards data: %v", err)
	}
	log.Println("Boards data loaded successfully")

	// 创建 tview 应用
	app := tview.NewApplication()

	// 创建页面管理器
	pages := tview.NewPages()

	// 创建页面导航器
	navigator := ui.NewPageNavigator(app, pages)

	// 初始化首页
	homePage := ui.CreateHomePage(navigator)
	pages.AddPage("home", homePage, true, true)

	// 初始化板块选择页面
	boardSelectorPage := ui.CreateBoardSelectorPage(navigator)
	pages.AddPage("board_selector", boardSelectorPage, true, false)

	// 设置全局输入捕获（全局快捷键）
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q', 'Q':
				// q 键退出程序
				app.Stop()
				return nil
			case 'h', 'H':
				// h 键返回首页
				navigator.Home()
				return nil
			}
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			// Backspace 返回上一页
			navigator.Pop()
			return nil
		}
		return event
	})

	// 设置根组件
	app.SetRoot(pages, true)

	// 启动应用
	if err := app.Run(); err != nil {
		log.Fatalf("Application error: %v", err)
	}

	log.Println("========== NGA Shell Stopped ==========")
}
