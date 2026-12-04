package report

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

func SplitPaths(fields, parents []string) ([][]int, error) {
	if len(fields) != len(parents) {
		return nil, fmt.Errorf("拆表字段与上级数量不一致")
	}
	paths := make([][]int, len(fields))
	positions := map[string]int{}
	for index, key := range fields {
		if _, exists := positions[key]; key == "" || exists {
			return nil, fmt.Errorf("拆表字段为空或重复")
		}
		if parent := parents[index]; parent != "" {
			position, ok := positions[parent]
			if !ok {
				return nil, fmt.Errorf("拆表上级必须在字段之前：%s", parent)
			}
			paths[index] = slices.Clone(paths[position])
		}
		paths[index] = append(paths[index], index)
		positions[key] = index
	}
	return paths, nil
}

func pathKey(values []string) string { encoded, _ := json.Marshal(values); return string(encoded) }

func pathCandidates(paths [][]int, fields []string, skuField string, rows []map[string]string, factoryField string, scope map[string]FactoryCoverage) ([][]string, error) {
	choices := make([]map[string][]string, len(paths))
	children := make([][]int, len(paths))
	for index, path := range paths {
		keys := make([]string, len(path))
		for depth, pos := range path {
			keys[depth] = fields[pos]
		}
		if len(path) > 1 {
			parent := path[len(path)-2]
			children[parent] = append(children[parent], index)
		}
		buckets := map[string]map[string]bool{}
		for _, row := range rows {
			if _, ok := scope[row[factoryField]]; !ok {
				continue
			}
			for _, tuple := range groupDimensions(keys, skuField, row) {
				prefix := pathKey(tuple[:len(tuple)-1])
				if buckets[prefix] == nil {
					buckets[prefix] = map[string]bool{}
				}
				buckets[prefix][tuple[len(tuple)-1]] = true
			}
		}
		choices[index] = map[string][]string{}
		for prefix, values := range buckets {
			choices[index][prefix] = slices.Sorted(maps.Keys(values))
		}
	}
	const capCount = maxReportGroups + 1
	counts := make([]map[string]int, len(paths))
	total := 1
	for index := len(paths) - 1; index >= 0; index-- {
		counts[index] = map[string]int{}
		for prefix, options := range choices[index] {
			var ancestors []string
			if err := json.Unmarshal([]byte(prefix), &ancestors); err != nil {
				return nil, err
			}
			choices[index][prefix] = slices.DeleteFunc(options, func(value string) bool {
				childPrefix := pathKey(append(ancestors, value))
				combinations := 1
				for _, child := range children[index] {
					combinations = min(capCount, combinations*counts[child][childPrefix])
				}
				counts[index][prefix] = min(capCount, counts[index][prefix]+combinations)
				return combinations == 0
			})
		}
		if len(paths[index]) == 1 {
			total = min(capCount, total*counts[index]["[]"])
		}
	}
	if total == 0 {
		return nil, nil
	}
	if total >= capCount {
		return nil, fmt.Errorf("拆表组合超过单批上限 %d", maxReportGroups)
	}
	result := make([][]string, 0, total)
	values := make([]string, len(fields))
	var visit func(int)
	visit = func(index int) {
		if index == len(paths) {
			result = append(result, slices.Clone(values))
			return
		}
		path := paths[index]
		prefix := make([]string, len(path)-1)
		for depth, pos := range path[:len(path)-1] {
			prefix[depth] = values[pos]
		}
		for _, value := range choices[index][pathKey(prefix)] {
			values[index] = value
			visit(index + 1)
		}
	}
	visit(0)
	return result, nil
}
