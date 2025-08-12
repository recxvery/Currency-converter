package main

import "fmt"

func delDup() {
	nums := []int{1, 2, 2, 3, 3, 3, 4, 5, 5, 6, 6, 6}

	unique := map[int]bool{}
	result := make([]int, 0)

	for _, num := range nums {
		if !unique[num] {
			result = append(result, num)
		}
		unique[num] = true
	}

	for _, num := range result {
		fmt.Print(num, " ")
	}
}
