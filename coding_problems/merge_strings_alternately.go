package main

import "fmt"

// mergeAlternately は2つの文字列を交互にマージする
func mergeAlternately(word1 string, word2 string) string {
	// TODO: ここに実装を書いてください
	result := []byte{}
	i, j := 0, 0

	for i < len(word1) || j < len(word2) {
		if i < len(word1) {
			result = append(result, word1[i])
			i++
		}

		if j < len(word2) {
			result = append(result, word2[j])
			j++
		}
	}

	return string(result)
}

func main() {
	// テストケース1: 同じ長さ
	fmt.Println("=== テストケース1 ===")
	word1, word2 := "abc", "pqr"
	fmt.Printf("Input:    word1=%q, word2=%q\n", word1, word2)
	fmt.Printf("Output:   %q\n", mergeAlternately(word1, word2))
	fmt.Printf("Expected: \"apbqcr\"\n\n")

	// テストケース2: word2 が長い
	fmt.Println("=== テストケース2 ===")
	word1, word2 = "ab", "pqrs"
	fmt.Printf("Input:    word1=%q, word2=%q\n", word1, word2)
	fmt.Printf("Output:   %q\n", mergeAlternately(word1, word2))
	fmt.Printf("Expected: \"apbqrs\"\n\n")

	// テストケース3: word1 が長い
	fmt.Println("=== テストケース3 ===")
	word1, word2 = "abcd", "pq"
	fmt.Printf("Input:    word1=%q, word2=%q\n", word1, word2)
	fmt.Printf("Output:   %q\n", mergeAlternately(word1, word2))
	fmt.Printf("Expected: \"apbqcd\"\n")
}
