package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Board 板块信息
type Board struct {
	FID  int    `json:"fid"`  // 板块 FID
	Name string `json:"name"` // 板块名称
}

// Category 板块分类
type Category struct {
	ID     string  `json:"id"`     // 分类 ID
	Name   string  `json:"name"`   // 分类名称
	Boards []Board `json:"boards"` // 该分类下的板块列表
}

// BoardsData 板块数据根结构
type BoardsData struct {
	Categories []Category `json:"categories"`
}

var (
	boardsFile string
	boardsData *BoardsData
)

func init() {
	// 获取程序运行目录
	exeDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get current directory: %v", err)
	}

	// 设置 boards.json 文件路径
	boardsFile = filepath.Join(exeDir, "boards.json")
}

// LoadBoards 加载板块列表
func LoadBoards() (*BoardsData, error) {
	// 如果已加载，直接返回缓存
	if boardsData != nil {
		return boardsData, nil
	}

	log.Printf("Loading boards from: %s", boardsFile)

	// 检查文件是否存在
	if _, err := os.Stat(boardsFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("boards.json not found: %w", err)
	}

	// 读取文件内容
	data, err := os.ReadFile(boardsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read boards.json: %w", err)
	}

	// 解析 JSON
	var boards BoardsData
	if err := json.Unmarshal(data, &boards); err != nil {
		return nil, fmt.Errorf("failed to parse boards.json: %w", err)
	}

	// 缓存数据
	boardsData = &boards

	log.Printf("Loaded %d categories", len(boards.Categories))
	return boardsData, nil
}

// GetAllBoards 获取所有板块（扁平化列表）
func GetAllBoards() ([]Board, error) {
	boards, err := LoadBoards()
	if err != nil {
		return nil, err
	}

	var allBoards []Board
	for _, category := range boards.Categories {
		allBoards = append(allBoards, category.Boards...)
	}

	return allBoards, nil
}

// GetBoardByFID 根据 FID 查找板块信息
func GetBoardByFID(fid int) (*Board, error) {
	boards, err := LoadBoards()
	if err != nil {
		return nil, err
	}

	for _, category := range boards.Categories {
		for i := range category.Boards {
			if category.Boards[i].FID == fid {
				return &category.Boards[i], nil
			}
		}
	}

	return nil, fmt.Errorf("board with FID %d not found", fid)
}

// GetCategoryByID 根据 ID 查找分类
func GetCategoryByID(id string) (*Category, error) {
	boards, err := LoadBoards()
	if err != nil {
		return nil, err
	}

	for i := range boards.Categories {
		if boards.Categories[i].ID == id {
			return &boards.Categories[i], nil
		}
	}

	return nil, fmt.Errorf("category with ID %s not found", id)
}

// SearchBoards 搜索板块（按名称模糊匹配）
func SearchBoards(keyword string) ([]Board, error) {
	boards, err := LoadBoards()
	if err != nil {
		return nil, err
	}

	keyword = strings.ToLower(keyword)
	var results []Board

	for _, category := range boards.Categories {
		for _, board := range category.Boards {
			if strings.Contains(strings.ToLower(board.Name), keyword) {
				results = append(results, board)
			}
		}
	}

	return results, nil
}

// GetFavoriteBoards 获取收藏板块的详细信息
// 使用严格模式：跳过无效的 FID，不创建占位符
func GetFavoriteBoards() ([]Board, error) {
	// 加载收藏的 FID 列表
	fids, err := LoadFavorites()
	if err != nil {
		return nil, err
	}

	var favoriteBoards []Board
	var missingFIDs []int

	for _, fid := range fids {
		board, err := GetBoardByFID(fid)
		if err != nil {
			// 记录缺失的 FID，但不创建占位符
			log.Printf("Warning: Board with FID %d not found in boards.json, skipping", fid)
			missingFIDs = append(missingFIDs, fid)
			continue
		}
		favoriteBoards = append(favoriteBoards, *board)
	}

	// 如果有缺失的 FID，记录警告信息
	if len(missingFIDs) > 0 {
		log.Printf("Found %d missing boards in favorites: %v", len(missingFIDs), missingFIDs)
		log.Printf("These FIDs are not present in boards.json and have been skipped")
		// 可选：未来可以实现自动清理功能
		// cleanupMissingFavorites(missingFIDs)
	}

	return favoriteBoards, nil
}
