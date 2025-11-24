package ui

import (
	"fmt"

	"github.com/rivo/tview"
)

// PageNavigator 页面导航器，用于管理页面栈和页面切换
type PageNavigator struct {
	app       *tview.Application
	pages     *tview.Pages
	pageStack []string // 页面栈，用于返回上一页
}

// NewPageNavigator 创建新的页面导航器
func NewPageNavigator(app *tview.Application, pages *tview.Pages) *PageNavigator {
	return &PageNavigator{
		app:       app,
		pages:     pages,
		pageStack: []string{},
	}
}

// Push 压入新页面到栈顶并显示
func (nav *PageNavigator) Push(pageName string) {
	// 将当前页面压入栈
	currentPage, _ := nav.pages.GetFrontPage()
	if currentPage != "" {
		nav.pageStack = append(nav.pageStack, currentPage)
	}

	// 切换到新页面
	nav.pages.SwitchToPage(pageName)
	nav.app.SetFocus(nav.pages)
}

// Pop 弹出栈顶页面，返回上一页
func (nav *PageNavigator) Pop() {
	if len(nav.pageStack) == 0 {
		// 栈为空，无法返回
		return
	}

	// 弹出上一页
	previousPage := nav.pageStack[len(nav.pageStack)-1]
	nav.pageStack = nav.pageStack[:len(nav.pageStack)-1]

	// 切换到上一页
	nav.pages.SwitchToPage(previousPage)
	nav.app.SetFocus(nav.pages)
}

// Home 返回首页
func (nav *PageNavigator) Home() {
	// 清空页面栈
	nav.pageStack = []string{}

	// 切换到首页
	nav.pages.SwitchToPage("home")
	nav.app.SetFocus(nav.pages)
}

// GetCurrentPage 获取当前页面名称
func (nav *PageNavigator) GetCurrentPage() string {
	page, _ := nav.pages.GetFrontPage()
	return page
}

// GetStackDepth 获取页面栈深度
func (nav *PageNavigator) GetStackDepth() int {
	return len(nav.pageStack)
}

// ShowModal 显示模态对话框
func (nav *PageNavigator) ShowModal(modal *tview.Modal) {
	nav.pages.AddPage("modal", modal, true, true)
	nav.app.SetFocus(modal)
}

// HideModal 隐藏模态对话框
func (nav *PageNavigator) HideModal() {
	nav.pages.RemovePage("modal")
	nav.app.SetFocus(nav.pages)
}

// ShowLoadingModal 显示加载中模态框
func ShowLoadingModal(nav *PageNavigator, message string) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{}).
		SetBackgroundColor(tview.Styles.PrimitiveBackgroundColor)

	nav.pages.AddPage("loading", modal, true, true)
	nav.app.Draw()
}

// HideLoadingModal 隐藏加载中模态框
func HideLoadingModal(nav *PageNavigator) {
	nav.pages.RemovePage("loading")
	nav.app.Draw()
}

// ShowErrorModal 显示错误提示模态框
func ShowErrorModal(nav *PageNavigator, message string) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"确定"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			nav.pages.RemovePage("error")
			nav.app.SetFocus(nav.pages)
		})

	nav.pages.AddPage("error", modal, true, true)
	nav.app.SetFocus(modal)
}

// ShowErrorModal 显示错误提示模态框（方法形式）
func (nav *PageNavigator) ShowErrorModal(title, message string) {
	modal := tview.NewModal().
		SetText(fmt.Sprintf("%s\n\n%s", title, message)).
		AddButtons([]string{"确定"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			nav.pages.RemovePage("error")
			nav.app.SetFocus(nav.pages)
		})

	nav.pages.AddPage("error", modal, true, true)
	nav.app.SetFocus(modal)
}

// ShowInfoModal 显示信息提示模态框
func (nav *PageNavigator) ShowInfoModal(title, message string) {
	modal := tview.NewModal().
		SetText(fmt.Sprintf("%s\n\n%s", title, message)).
		AddButtons([]string{"确定"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			nav.pages.RemovePage("info")
			nav.app.SetFocus(nav.pages)
		})

	nav.pages.AddPage("info", modal, true, true)
	nav.app.SetFocus(modal)
}

// PushDynamic 动态创建页面并压入栈顶
func (nav *PageNavigator) PushDynamic(pageName string, createPage func() tview.Primitive) {
	// 将当前页面压入栈
	currentPage, _ := nav.pages.GetFrontPage()
	if currentPage != "" {
		nav.pageStack = append(nav.pageStack, currentPage)
	}

	// 动态创建并添加页面
	page := createPage()
	nav.pages.AddPage(pageName, page, true, true)

	nav.app.SetFocus(nav.pages)
}

// WrapWithFooter 将主内容区域和底部操作提示组合
func WrapWithFooter(content tview.Primitive, footerText string) *tview.Flex {
	footer := tview.NewTextView().
		SetText(footerText).
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true)

	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(content, 0, 1, true).
		AddItem(footer, 1, 0, false)

	return flex
}
