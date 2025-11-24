package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Config 应用配置结构体
type Config struct {
	Favorites []int `json:"favorites"` // 收藏的板块 FID 列表
}

var (
	configDir  string
	configFile string
)

func init() {
	// 获取程序运行目录
	exeDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get current directory: %v", err)
	}

	// 设置配置目录和文件路径（程序目录下的 config 子目录）
	configDir = filepath.Join(exeDir, "config")
	configFile = filepath.Join(configDir, "favorites.json")

	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		log.Fatalf("Failed to create config directory: %v", err)
	}
}

// LoadFavorites 加载收藏的板块列表
func LoadFavorites() ([]int, error) {
	log.Printf("Loading favorites from: %s", configFile)

	// 检查配置文件是否存在
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		log.Println("Config file does not exist, returning empty favorites")
		// 文件不存在，返回空列表
		return []int{}, nil
	}

	// 读取文件内容
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 解析 JSON
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	log.Printf("Loaded %d favorites", len(config.Favorites))
	return config.Favorites, nil
}

// SaveFavorites 保存收藏的板块列表
func SaveFavorites(fids []int) error {
	log.Printf("Saving %d favorites to: %s", len(fids), configFile)

	// 构建配置对象
	config := Config{
		Favorites: fids,
	}

	// 转换为 JSON（带缩进，方便人工阅读）
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// 写入文件
	if err := os.WriteFile(configFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	log.Println("Favorites saved successfully")
	return nil
}

// AddFavorite 添加收藏板块
func AddFavorite(fid int) error {
	favorites, err := LoadFavorites()
	if err != nil {
		return err
	}

	// 检查是否已存在
	for _, f := range favorites {
		if f == fid {
			log.Printf("FID %d already in favorites", fid)
			return nil
		}
	}

	// 添加并保存
	favorites = append(favorites, fid)
	return SaveFavorites(favorites)
}

// RemoveFavorite 移除收藏板块
func RemoveFavorite(fid int) error {
	favorites, err := LoadFavorites()
	if err != nil {
		return err
	}

	// 查找并移除
	newFavorites := []int{}
	found := false
	for _, f := range favorites {
		if f == fid {
			found = true
			continue
		}
		newFavorites = append(newFavorites, f)
	}

	if !found {
		log.Printf("FID %d not found in favorites", fid)
		return nil
	}

	// 保存
	return SaveFavorites(newFavorites)
}

// IsFavorite 检查板块是否已收藏
func IsFavorite(fid int) (bool, error) {
	favorites, err := LoadFavorites()
	if err != nil {
		return false, err
	}

	for _, f := range favorites {
		if f == fid {
			return true, nil
		}
	}

	return false, nil
}

// ToggleFavorite 切换收藏状态
func ToggleFavorite(fid int) error {
	isFav, err := IsFavorite(fid)
	if err != nil {
		return err
	}

	if isFav {
		return RemoveFavorite(fid)
	}

	return AddFavorite(fid)
}
