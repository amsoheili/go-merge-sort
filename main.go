package main

import "fmt"

func main() {
	merged := mergeSort([]int{1, 4, 2, 9, 6, 5, 63, 0, 2})
	fmt.Println(merged)
}

func mergeSort(arr []int) []int {
	if len(arr) == 1 {
		return arr
	}
	middle := len(arr) / 2
	fmt.Println(middle)
	leftSide := arr[:middle]
	rightSide := arr[middle:]
	return mergeSortedArrays(mergeSort(leftSide), mergeSort(rightSide))
}

func mergeSortedArrays(arr1 []int, arr2 []int) []int {
	tempArr := []int{}
	p1 := 0
	p2 := 0
	for p1 < len(arr1) || p2 < len(arr2) {
		// fmt.Printf("p1: %v\tp2: %v\t tempArr: %v\n", p1, p2, tempArr)
		if p1 == len(arr1) {
			tempArr = append(tempArr, arr2[p2])
			p2++
			continue
		} else if p2 == len(arr2) {
			tempArr = append(tempArr, arr1[p1])
			p1++
			continue
		}
		if arr1[p1] < arr2[p2] {
			tempArr = append(tempArr, arr1[p1])
			p1++
		} else {
			tempArr = append(tempArr, arr2[p2])
			p2++
		}
	}
	return tempArr
}
