package scanner

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"sync"
)

type OUIDatabase struct {
	vendors map[string]string
	mutex   sync.RWMutex
}

func NewOUIDatabase() *OUIDatabase {
	oui := &OUIDatabase{
		vendors: make(map[string]string),
	}
	oui.loadDatabase()
	return oui
}

func (o *OUIDatabase) loadDatabase() {
	file, err := os.Open("data/mac.csv")
	if err != nil {
		fmt.Printf("Failed to open MAC database: %v\n", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Printf("Failed to read MAC database: %v\n", err)
		return
	}

	o.mutex.Lock()
	defer o.mutex.Unlock()

	for i, record := range records {
		if i == 0 || len(record) < 3 {
			continue // Skip header and invalid records
		}

		assignment := record[1]
		orgName := record[2]

		// Convert assignment to MAC prefix format (remove colons/hyphens)
		macPrefix := strings.ToUpper(strings.ReplaceAll(assignment, ":", ""))
		macPrefix = strings.ReplaceAll(macPrefix, "-", "")

		if len(macPrefix) >= 6 {
			prefix := macPrefix[:6] // Take first 6 characters (3 bytes)
			o.vendors[prefix] = orgName
		}
	}

	fmt.Printf("Loaded %d MAC vendor entries\n", len(o.vendors))
}

func (o *OUIDatabase) LookupVendor(mac string) string {
	if mac == "" {
		return ""
	}

	// Clean MAC address format
	cleanMAC := strings.ToUpper(strings.ReplaceAll(mac, ":", ""))
	cleanMAC = strings.ReplaceAll(cleanMAC, "-", "")

	if len(cleanMAC) < 6 {
		return ""
	}

	// Get first 6 characters (OUI)
	oui := cleanMAC[:6]

	o.mutex.RLock()
	vendor, exists := o.vendors[oui]
	o.mutex.RUnlock()

	if exists {
		return vendor
	}

	return "Unknown"
}

func (o *OUIDatabase) ReloadDatabase() {
	o.loadDatabase()
}
