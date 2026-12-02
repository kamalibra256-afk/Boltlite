package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func loadTable(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	res := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			res[parts[0]] = parts[1]
		}
	}
	return res, nil
}

func CompactSStables(olderpath, newpath, outpath string) error {
	newer, err := loadTable(newpath)
	if err != nil {
		return err
	}
	older, err := loadTable(olderpath)
	if err != nil {
		return err
	}

	merged := make(map[string]string)
	for k, v := range older {
		merged[k] = v 
	}
    for k, v := range newer {
		merged[k] = v
	}

	keys :=make([]string, 0, len(merged))
	for k := range merged {
		if merged[k] != Tombstone {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k :=range keys {
		fmt.Fprintf(&b, "%s=%s\n", k, merged[k])
	}
	return os.WriteFile(outpath, []byte(b.String()), 0644)
}

