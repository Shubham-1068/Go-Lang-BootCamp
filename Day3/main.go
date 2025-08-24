package main

import (
	"fmt"
	"sort"
)

func main() {
	var arr = []int{2, 5, 1, -8}

	fmt.Println("Before sorting : ", arr)

	sort.Ints(arr)

	fmt.Println("After sorting : ", arr)

	//task_2

	var arr2 = []int{}

	fmt.Print("Enter the no. of elements : ")
	var n int
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		var t int
		fmt.Scan(&t)

		arr2 = append(arr2, t)
	}

	fmt.Println("The entered elements are :", arr2)

	sort.Ints(arr2)

	fmt.Println("The elements after sorting for Binary Search are :", arr2)

	fmt.Print("Enter the elements to search : ")
	var tar int
	fmt.Scan(&tar)

	res := bs(arr2, tar)
	if res == -1 {
		fmt.Println("Element not found !")
	} else {
		fmt.Println("Element found at :", res)
	}
}

func bs(arr []int, t int) int {
	pos := -1

	l := 0
	h := len(arr) - 1

	for l <= h {
		m := l + (h-l)/2
		if arr[m] == t {
			pos = m
			break
		} else if arr[m] > t {
			h = m - 1
		} else {
			l = m + 1
		}
	}

	return pos
}
