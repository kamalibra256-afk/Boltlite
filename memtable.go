package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

const Tombstone = "__TOMBSTONE__"

type MemTable struct {
	entries map[string]string
}

func NewMemTable() *MemTable {
	return &MemTable{entries: make(map[string]string)}
}

func (m *MemTable) Put(key, val string) {
	m.entries[key] = val
}

func (m *MemTable) Delete(key string) {
	m.entries[key] = Tombstone
}

//Flush writes all keys sorted alphabetically to SStable file
func (m *MemTable) Flush(path string) error {
	keys := make([]string, 0, len(m.entries))
	for k := range m.entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s\n", k, m.entries[k])
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}

func ReadSSTable(path, targetKey string) (string, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", false, err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 && parts[0] == targetKey {
			if parts[1] == Tombstone { 
				return "", false, nil
			}
		return parts[1], true, nil
        }

	}
	return "", false, nil
}

