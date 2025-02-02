package main

import (
	"fmt"
	"os"
	"sort"
)

const (
	inputNumbers = 12500
	medianOffset = 45
)


func main() {
	var num int    // Variable to store the input number
	arr := []int{} // Initializing an empty slice to store numbers

	// Loop to read 12,500 numbers from standard input
	for i := 0; i < inputNumbers; i++ {
		fmt.Fscan(os.Stdin, &num) // Read an integer from stdin
		arr = append(arr, num)    // Append the number to the slice

		// Calculate the minimum and maximmum bound of the range based on the median
		min, max := Range(arr)

		// Print the min and max bound
		fmt.Println(min, max)
	}
}

func CalculateMedian(numbers []int) int {
	// Sort the slice
	sort.Ints(numbers)

	n := len(numbers)
	var median int

	// Check if the number of elements is odd
	if n%2 == 1 {
		// Median is the middle element
		median = numbers[n/2]
	} else if n%2 == 0 {
		// Median is the average of the two middle elements
		mid1 := numbers[(n/2)-1]
		mid2 := numbers[n/2]
		median = (mid1+mid2) / 2
	}
	return median
}

// Range calculates the median and returns the lower bound (median - 45) 
// and upper bound (median + 45) of the range.
func Range(arr []int) (int, int) {
	median := CalculateMedian(arr) // Get the median of the current array
	min := median - medianOffset    // Calculate minimum bound
	max := median + medianOffset     // Calculate maximmum bound
	return min, max        // Return both values
}