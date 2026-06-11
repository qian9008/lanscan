package vendor

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
)

type VendorDB struct {
	vendors map[string]string
	mutex   sync.RWMutex
}

var (
	instance *VendorDB
	once     sync.Once
)

// GetVendorDB 获取单例实例
func GetVendorDB() *VendorDB {
	once.Do(func() {
		instance = &VendorDB{
			vendors: make(map[string]string),
		}
	})
	return instance
}

// LoadFromFile 从TXT文件加载MAC厂商数据库
func (v *VendorDB) LoadFromFile(filename string) error {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open vendor file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineCount := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue // 跳过空行和注释
		}

		// 解析格式：MAC前缀 厂商名称（空格分隔）
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue // 跳过格式错误的行
		}

		macPrefix := parts[0]
		vendor := strings.Join(parts[1:], " ") // 厂商名称可能包含空格

		// 标准化MAC前缀格式（添加冒号分隔符）
		if len(macPrefix) == 6 {
			macPrefix = fmt.Sprintf("%s:%s:%s",
				macPrefix[0:2], macPrefix[2:4], macPrefix[4:6])
		}

		if macPrefix != "" && vendor != "" {
			v.vendors[macPrefix] = vendor
			lineCount++
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading vendor file: %v", err)
	}

	fmt.Printf("Loaded %d MAC vendor entries from %s\n", lineCount, filename)
	return nil
}

// Lookup 查找MAC地址对应的厂商
func (v *VendorDB) Lookup(mac string) string {
	if len(mac) < 8 {
		return "Unknown"
	}

	// 标准化MAC地址格式
	mac = strings.ToUpper(mac)
	mac = strings.ReplaceAll(mac, "-", ":")
	mac = strings.ReplaceAll(mac, ".", ":")

	// 取前3段（前8位）
	parts := strings.Split(mac, ":")
	if len(parts) < 3 {
		return "Unknown"
	}

	prefix := fmt.Sprintf("%s:%s:%s", parts[0], parts[1], parts[2])

	v.mutex.RLock()
	defer v.mutex.RUnlock()

	vendor, exists := v.vendors[prefix]
	if !exists {
		return "Unknown"
	}

	return vendor
}

// GetStats 获取数据库统计信息
func (v *VendorDB) GetStats() (int, int) {
	v.mutex.RLock()
	defer v.mutex.RUnlock()

	total := len(v.vendors)
	// 这里可以添加更多统计信息
	return total, total
}
