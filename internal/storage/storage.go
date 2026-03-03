package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sync"
)

// Storage 数据存储接口
type Storage struct {
	dataDir string
	mu      sync.RWMutex
}

// DataItem 存储的数据项
type DataItem struct {
	Encrypted  string `json:"encrypted"`
	CryptoType string `json:"crypto_type"`
}

// New 创建新的存储实例
func New(dataDir string) (*Storage, error) {
	// 创建数据目录
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %v", err)
	}

	return &Storage{
		dataDir: dataDir,
	}, nil
}

// Save 保存数据
func (s *Storage) Save(uuid string, item *DataItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 清理 uuid，防止路径遍历攻击
	uuid = path.Base(uuid)
	if uuid == "." || uuid == ".." || uuid == "" {
		return fmt.Errorf("invalid uuid")
	}

	filePath := filepath.Join(s.dataDir, uuid+".json")

	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %v", err)
	}

	// 写入文件
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %v", err)
	}

	return nil
}

// Get 获取数据
func (s *Storage) Get(uuid string) (*DataItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 清理 uuid，防止路径遍历攻击
	uuid = path.Base(uuid)
	if uuid == "." || uuid == ".." || uuid == "" {
		return nil, fmt.Errorf("invalid uuid")
	}

	filePath := filepath.Join(s.dataDir, uuid+".json")

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("not found")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}

	var item DataItem
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %v", err)
	}

	return &item, nil
}

// Delete 删除数据
func (s *Storage) Delete(uuid string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	uuid = path.Base(uuid)
	if uuid == "." || uuid == ".." || uuid == "" {
		return fmt.Errorf("invalid uuid")
	}

	filePath := filepath.Join(s.dataDir, uuid+".json")
	return os.Remove(filePath)
}

// List 列出所有存储的 UUID
func (s *Storage) List() ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entries, err := os.ReadDir(s.dataDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %v", err)
	}

	var uuids []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			uuid := entry.Name()[:len(entry.Name())-5] // 移除 .json 后缀
			uuids = append(uuids, uuid)
		}
	}

	return uuids, nil
}
