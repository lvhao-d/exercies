package main

import (
	"math"
	"sort"
	"time"
)

//## Array of Multiples
// Create a function that takes two numbers as arguments (num, length) and returns an array of multiples of num until the array length reaches length.
// Examples

// ```
// arrayOfMultiples(7, 5) ➞ [7, 14, 21, 28, 35]

// arrayOfMultiples(12, 10) ➞ [12, 24, 36, 48, 60, 72, 84, 96, 108, 120]

// arrayOfMultiples(17, 6) ➞ [17, 34, 51, 68, 85, 102]
// ```

func arrayOfMultiples(num, length int) []int {
	result := make([]int, 0, length)
	for i := 1; i <= length; i++ {
		result = append(result, num*i)
	}
	return result
}

// ---------------------------------------------------------

// ## Return the Objects Keys and Values

// Create a function that takes an object and returns the keys and values as separate arrays. Return the keys sorted alphabetically, and their corresponding values in the same order.

// Examples

// ```
// keysAndValues({ a: 1, b: 2, c: 3 })
// ➞ [["a", "b", "c"], [1, 2, 3]]

// keysAndValues({ a: "Apple", b: "Microsoft", c: "Google" })
// ➞ [["a", "b", "c"], ["Apple", "Microsoft", "Google"]]

// keysAndValues({ key1: true, key2: false, key3: undefined })
// ➞ [["key1", "key2", "key3"], [true, false, undefined]]
// ```

// Notes: Remember to sort the keys.

// -------------------------------------------------------------
func keysAndValues(obj map[string]interface{}) [][]interface{} {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	keysI := make([]interface{}, len(keys))
	values := make([]interface{}, len(keys))

	for i, k := range keys {
		keysI[i] = k
		values[i] = obj[k]
	}

	return [][]interface{}{keysI, values}
}

// ## Integer Digits Count

// Create a function that counts the integer's number of digits.

// Examples

// ```
// count(318) ➞ 3

// count(-92563) ➞ 5

// count(4666) ➞ 4

// count(-314890) ➞ 6

// count(654321) ➞ 6

// count(638476) ➞ 6
// ```

// Notes:
// - For an added challenge, try to solve this without using strings.
// - Alternatively, you can solve this via a recursive approach.

// -----------------

func count(num int) int {
	if num < 0 {
		num = -num
	}
	count := 0
	for num > 0 {
		num /= 10
		count++
	}
	return count
}

// ## Find the Second Largest Number

// Create a function that takes an array of numbers and returns the second largest number.

// Examples

// ```
// secondLargest([10, 40, 30, 20, 50]) ➞ 40

// secondLargest([25, 143, 89, 13, 105]) ➞ 105

// secondLargest([54, 23, 11, 17, 10]) ➞ 23
// ```

// Notes: There will be at least 3 numbers in the array.

// -----------------
func secondLargest(nums []int) int {
	largest, second := math.MinInt64, math.MinInt64
	for _, n := range nums {
		if n > largest {
			second = largest
			largest = n
		} else if n > second && n != largest {
			second = n
		}
	}
	return second
}

// ## Square Every Digit

// Create a function that squares every digit of a number.

// Examples

// ```
// squareDigits(9119) ➞ 811181

// squareDigits(2483) ➞ 416649

// squareDigits(3212) ➞ 9414

// ```

// Notes: The function receives an integer and must return an integer.

// -----------------
func squareDigits(num int) int {
	result := 0
	multiplier := 1

	for num > 0 {
		digit := num % 10
		squared := digit * digit
		result += squared * multiplier
		if squared >= 10 {
			multiplier *= 100
		} else {
			multiplier *= 10
		}
		num /= 10
	}

	return result
}

// ## Move Capital Letters to the Front

// Create a function that moves all capital letters to the front of a word.

// Examples

// ```
// capToFront("hApPy") ➞ "APhpy"

// capToFront("moveMENT") ➞ "MENTmove"

// capToFront("shOrtCAKE") ➞ "OCAKEshrt"
// ```

// Notes: Keep the original relative order of the upper and lower case letters the same.

// -----------------
func capToFront(s string) string {
	upper := ""
	lower := ""
	for _, char := range s {
		if char >= 'A' && char <= 'Z' {
			upper += string(char)
		} else {
			lower += string(char)
		}
	}
	return upper + lower
}

// ## Mirror Array

// Given an integer array, transform that array into a mirror.

// Examples

// ```
// mirror([0, 2, 4, 6]) ➞ [0, 2, 4, 6, 4, 2, 0]

// mirror([1, 2, 3, 4, 5]) ➞ [1, 2, 3, 4, 5, 4, 3, 2, 1]

// mirror([3, 5, 6, 7, 8]) ➞ [3, 5, 6, 7, 8, 7, 6, 5, 3]
// ```

// Notes: Do not repeat the last item of the given array.

// -----------------
func mirror(arr []int) []int {
	mirrored := make([]int, len(arr)*2-1)
	copy(mirrored, arr)
	for i := len(arr) - 2; i >= 0; i-- {
		mirrored[len(arr)+(len(arr)-2-i)] = arr[i]
	}
	return mirrored
}

// ## How Many Days Between Two Dates

// Create a function that takes two dates and returns the number of days between the first and second date.

// Examples

// ```
// getDays(
//   new Date("June 14, 2019"),
//   new Date("June 20, 2019")
// ) ➞ 6

// getDays(
//   new Date("December 29, 2018"),
//   new Date("January 1, 2019")
// ) ➞ 3
// // Dates may not all be in the same month/year.

// getDays(
//
//	new Date("July 20, 2019"),
//	new Date("July 30, 2019")
//
// ) ➞ 10
// ```
func getDays(date1, date2 string) int {
	layout := "January 2, 2006"
	d1, err1 := time.Parse(layout, date1)
	d2, err2 := time.Parse(layout, date2)
	if err1 != nil || err2 != nil {
		return -1
	}
	return int(d2.Sub(d1).Hours() / 24)
}

// func main() {
// 	fmt.Println("Array of Multiples:", arrayOfMultiples(7, 5))
// 	fmt.Println("Integer Digits Count:", count(3178688))
// 	fmt.Println("Keys and Values:", keysAndValues(map[string]interface{}{"a": 1, "b": 2, "c": 3}))
// 	fmt.Println("Second Largest Number:", secondLargest([]int{10, 40, 30, 20, 50}))
// 	fmt.Println("Square Every Digit:", squareDigits(12716))
// 	fmt.Println("Mirror Array:", mirror([]int{0, 2, 4, 6}))
// 	fmt.Println("getDays:", getDays("June 14, 2019", "June 20, 2020"))
// 	fmt.Println("Cap to Front:", capToFront("hApPy"))
// }
