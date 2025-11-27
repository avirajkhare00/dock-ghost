package analyzer

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type Change struct {
	Path string
	Old  interface{}
	New  interface{}
}

func DiffConfigs(config1, config2 string) ([]Change, error) {
	var m1, m2 map[string]interface{}
	if err := json.Unmarshal([]byte(config1), &m1); err != nil {
		return nil, fmt.Errorf("failed to parse config1: %w", err)
	}
	if err := json.Unmarshal([]byte(config2), &m2); err != nil {
		return nil, fmt.Errorf("failed to parse config2: %w", err)
	}

	return compareMaps("", m1, m2), nil
}

func compareMaps(prefix string, m1, m2 map[string]interface{}) []Change {
	var changes []Change

	// Check for keys in m1
	for k, v1 := range m1 {
		path := k
		if prefix != "" {
			path = prefix + "." + k
		}

		v2, ok := m2[k]
		if !ok {
			changes = append(changes, Change{Path: path, Old: v1, New: "<missing>"})
			continue
		}

		if !reflect.DeepEqual(v1, v2) {
			// If both are maps, recurse
			if map1, ok1 := v1.(map[string]interface{}); ok1 {
				if map2, ok2 := v2.(map[string]interface{}); ok2 {
					changes = append(changes, compareMaps(path, map1, map2)...)
					continue
				}
			}
			changes = append(changes, Change{Path: path, Old: v1, New: v2})
		}
	}

	// Check for keys in m2 that are not in m1
	for k, v2 := range m2 {
		path := k
		if prefix != "" {
			path = prefix + "." + k
		}

		if _, ok := m1[k]; !ok {
			changes = append(changes, Change{Path: path, Old: "<missing>", New: v2})
		}
	}

	return changes
}
