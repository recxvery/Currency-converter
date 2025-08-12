package main

import "fmt"

func Map() {
	// nums := []int{2, 7, 11, 5}
	// target := 9

	fmt.Println(isPalindrome(121))
	fmt.Println(isPalindrome(-121))
	fmt.Println(isPalindrome(10))
}

func reversed(n int) int {
	reversedInt := 0
	for n > 0 {
		remainder := n % 10      //1
		reversedInt *= 10        //0
		reversedInt += remainder //1
		n /= 10                  //
	}
	return reversedInt
}

func isPalindrome(x int) bool {
	if x < 0 {
		return false
	} else if x == reversed(x) {
		return true
	} else {
		return false
	}
}
