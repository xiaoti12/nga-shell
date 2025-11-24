# NGA Shell

NGA 论坛的终端 TUI 客户端，基于 Go 和 tview 构建。

## 项目结构

```
nga-shell/
├── main.go              # 应用入口，全局控制和快捷键
├── boards.json          # 板块列表数据（简化版）
├── parse/               # NGA 数据解析模块
│   ├── common.go        # HTTP 请求和反爬虫处理
│   ├── parse_thread.go  # 板块帖子列表解析
│   └── parse_doc.go     # 帖子内容解析（两遍解析法）
├── ui/                  # TUI 界面模块
│   └── navigator.go     # 页面导航器和模态框
├── config/              # 配置管理模块
│   ├── config.go        # 收藏板块配置读写
│   ├── boards.go        # 板块列表加载和查询
│   └── favorites.json   # 用户收藏的板块列表
└── .doc/                # 文档目录
    ├── prd.md           # 产品需求文档
    └── tdd.md           # 技术设计文档
```

## 技术栈

- **语言**: Go 1.24+
- **TUI 框架**: [tview](https://github.com/rivo/tview)
- **HTTP 客户端**: [resty/v2](https://github.com/go-resty/resty)
- **HTML 解析**: [goquery](https://github.com/PuerkitoBio/goquery)
- **编码处理**: golang.org/x/text

## 已实现功能

### 核心模块

1. **NGA Client (parse/common.go)**
   - HTTP 请求封装
   - 自动 Cookie 管理
   - 403 反爬虫机制处理（自动提取 guestJs 并重试）
   - GBK 到 UTF-8 编码转换

2. **帖子列表解析 (parse/parse_thread.go)**
   - 解析板块帖子列表
   - 提取标题、链接、时间、回复数等信息
   - 标题清洗和时间格式化

3. **帖子内容解析 (parse/parse_doc.go)**
   - 两遍解析法实现
   - 第一遍：构建 PID 到内容的映射
   - 第二遍：解析内容和引用关系
   - 支持 [pid=...] 和 [quote]...[/quote] 格式
   - UBB 标签清理

4. **配置管理 (config/)**
   - **config.go**: 收藏板块列表持久化（config/favorites.json）
   - **boards.go**: 板块列表加载和查询
   - 板块数据管理：LoadBoards, GetBoardByFID, SearchBoards
   - 收藏管理：AddFavorite, RemoveFavorite, ToggleFavorite

5. **UI 导航器 (ui/navigator.go)**
   - 页面栈管理
   - 页面跳转（Push/Pop/Home）
   - 模态框支持（加载中、错误提示）
   - 底部操作提示封装

6. **主入口 (main.go)**
   - tview 应用初始化
   - 全局快捷键设置
     - `q`: 退出程序
     - `h`: 返回首页
     - `Backspace`: 返回上一页
   - 日志重定向到文件

## 快速开始

### 安装依赖

```bash
go mod tidy
```

### 运行程序

```bash
go run main.go
```

### 编译

```bash
go build -o nga-shell
```

## 全局快捷键

- `q` - 退出程序
- `h` - 返回首页
- `Backspace` - 返回上一页
- `Enter` - 选择/确认
- `↑↓` - 上下导航

## 数据文件

### 板块列表 (boards.json)

包含所有可用板块的列表，按分类组织：

```json
{
  "categories": [
    {
      "id": "wow",
      "name": "魔兽世界",
      "boards": [
        { "fid": 7, "name": "艾泽拉斯议事厅" },
        { "fid": 230, "name": "艾泽拉斯风纪委员会" }
      ]
    }
  ]
}
```

### 用户收藏 (config/favorites.json)

存储用户收藏的板块 FID 列表：

```json
{
  "favorites": [
    -447601,
    -7,
    123456
  ]
}
```

## 日志

程序运行日志保存在当前目录的 `nga-shell.log` 文件中。

## 待实现功能

- [ ] 首页收藏板块列表加载
- [ ] 板块选择页面（一级/二级/三级板块）
- [ ] 板块帖子列表页面
- [ ] 帖子详情页面
- [ ] 翻页功能
- [ ] 板块搜索功能

## 开发说明

项目严格遵循 TDD 文档中的设计：

1. **分层架构**: Presentation Layer (UI) -> Service Layer -> Data Layer
2. **关注点分离**: UI 不包含业务逻辑，仅负责展示
3. **并发模型**: 网络请求在 goroutine 中执行，UI 更新通过 `app.QueueUpdateDraw()`
4. **错误处理**: 使用模态框提示用户，详细日志记录到文件

## 许可证

MIT
