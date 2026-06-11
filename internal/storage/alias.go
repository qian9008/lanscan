package storage

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"sync"
)

// AliasStorage 管理MAC地址别名
type AliasStorage struct {
	file    string
	aliases map[string]string // MAC -> Alias
	mutex   sync.RWMutex
}

// NewAliasStorage 创建新的别名存储
func NewAliasStorage(file string) *AliasStorage {
	as := &AliasStorage{
		file:    file,
		aliases: make(map[string]string),
	}
	as.load()
	return as
}

// load 加载别名文件
func (as *AliasStorage) load() {
	as.mutex.Lock()
	defer as.mutex.Unlock()

	if data, err := os.ReadFile(as.file); err == nil {
		if err := json.Unmarshal(data, &as.aliases); err == nil {
			log.Printf("AliasStorage: Loaded %d aliases from %s", len(as.aliases), as.file)
		} else {
			log.Printf("AliasStorage: Failed to parse alias file %s: %v", as.file, err)
		}
	} else {
		log.Printf("AliasStorage: Alias file %s not found, starting fresh", as.file)
	}
}

// save 保存别名文件
func (as *AliasStorage) save() {
	as.mutex.Lock()
	defer as.mutex.Unlock()

	jsonData, err := json.MarshalIndent(as.aliases, "", "  ")
	if err != nil {
		return
	}

	if err := os.WriteFile(as.file, jsonData, 0644); err != nil {
		log.Printf("AliasStorage: Failed to save aliases to %s: %v", as.file, err)
		return
	}

	log.Printf("AliasStorage: Saved %d aliases to %s", len(as.aliases), as.file)
}

// SetAlias 设置MAC地址别名
func (as *AliasStorage) SetAlias(mac, alias string) {
	as.mutex.Lock()
	defer as.mutex.Unlock()

	if alias == "" {
		// 删除别名
		delete(as.aliases, mac)
		log.Printf("AliasStorage: Removed alias for MAC %s", mac)
	} else {
		// 设置别名
		as.aliases[mac] = alias
		log.Printf("AliasStorage: Set alias for MAC %s to: %s", mac, alias)
	}

	// 异步保存，避免阻塞API
	go func() {
		as.save()
	}()
}

// GetAlias 获取MAC地址别名（大小写不敏感）
func (as *AliasStorage) GetAlias(mac string) string {
	as.mutex.RLock()
	defer as.mutex.RUnlock()

	// 首先尝试直接匹配
	if alias, exists := as.aliases[mac]; exists {
		return alias
	}

	// 如果直接匹配失败，尝试大小写不敏感匹配
	upperMac := strings.ToUpper(mac)
	lowerMac := strings.ToLower(mac)

	// 检查大写版本
	if alias, exists := as.aliases[upperMac]; exists {
		return alias
	}

	// 检查小写版本
	if alias, exists := as.aliases[lowerMac]; exists {
		return alias
	}

	// 遍历所有别名进行模糊匹配（处理不同格式）
	for storedMac, alias := range as.aliases {
		// 标准化存储的MAC地址
		normalizedStored := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(storedMac, "-", ":"), ".", ":"))
		// 标准化查询的MAC地址
		normalizedQuery := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(mac, "-", ":"), ".", ":"))

		if normalizedStored == normalizedQuery {
			return alias
		}
	}

	return ""
}

// GetAllAliases 获取所有别名
func (as *AliasStorage) GetAllAliases() map[string]string {
	as.mutex.RLock()
	defer as.mutex.RUnlock()

	result := make(map[string]string)
	for mac, alias := range as.aliases {
		result[mac] = alias
	}
	return result
}
