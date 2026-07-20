package main

import (
	"fmt"
	"strconv"
	"strings"
)

func parseScores(input string) (map[string]int, error) {
	scores := make(map[string]int)
	items := strings.Split(input, ",")

	for _, item := range items {
		parts := strings.Split(item, ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("形式が不正です: %q", item)
		}
		parts[0] = strings.TrimSpace(parts[0])
		parts[1] = strings.TrimSpace(parts[1])
		score, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("変換失敗: %w", err)
		}
		if score < 0 || score > 100 {
			return nil, fmt.Errorf("点数が範囲外です: %d", score)
		}
		_, ok := scores[parts[0]]
		if ok {
			return nil, fmt.Errorf("重複した名前です: %s", parts[0])
		}
		scores[parts[0]] = score
	}
	return scores, nil
}

func main() {
	scores, err := parseScores("Alice:80,Bob:70,Alice:2")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(scores)
}
