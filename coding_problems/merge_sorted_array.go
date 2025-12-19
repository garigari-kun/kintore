package main

import "fmt"

func merge(nums1 []int, m int, nums2 []int, n int) {
	p1 := m - 1
	p2 := n - 1
	p := m + n - 1 // 書き込み位置

	for p2 >= 0 {
		if p1 >= 0 && nums1[p1] > nums2[p2] {
			nums1[p] = nums1[p1]
			p1--
		} else {
			nums1[p] = nums2[p2]
			p2--
		}
		p--
	}
}

func main() {
	// テストケース1
	nums1 := []int{1, 2, 3, 0, 0, 0}
	nums2 := []int{2, 5, 6}
	m, n := 3, 3

	fmt.Println("=== テストケース1 ===")
	fmt.Printf("Before: nums1=%v, nums2=%v\n", nums1, nums2)

	merge(nums1, m, nums2, n)

	fmt.Printf("After:  nums1=%v\n", nums1)
	fmt.Printf("Expected:     [1 2 2 3 5 6]\n")
	fmt.Println()

	// テストケース2: nums2 が空
	nums1_2 := []int{1}
	nums2_2 := []int{}
	m2, n2 := 1, 0

	fmt.Println("=== テストケース2 ===")
	fmt.Printf("Before: nums1=%v, nums2=%v\n", nums1_2, nums2_2)

	merge(nums1_2, m2, nums2_2, n2)

	fmt.Printf("After:  nums1=%v\n", nums1_2)
	fmt.Printf("Expected:     [1]\n")
	fmt.Println()

	// テストケース3: nums1 が空
	nums1_3 := []int{0}
	nums2_3 := []int{1}
	m3, n3 := 0, 1

	fmt.Println("=== テストケース3 ===")
	fmt.Printf("Before: nums1=%v, nums2=%v\n", nums1_3, nums2_3)

	merge(nums1_3, m3, nums2_3, n3)

	fmt.Printf("After:  nums1=%v\n", nums1_3)
	fmt.Printf("Expected:     [1]\n")
}
