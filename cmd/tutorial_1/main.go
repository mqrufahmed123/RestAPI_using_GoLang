package main

import (
	"errors"
	"fmt"
)

func intDiv(numerator int, denominator int) (int, int, error) {

	var err error
	if denominator == 0 {
		err = errors.New("Cannot divide by zero")
		return 0, 0, err
	}

	result := numerator / denominator
	remainder := numerator % denominator
	return result, remainder, err
}

func add(a int, b int) int {
	return a + b
}

func getValues() (int, string) {
	return 18, "Maruf"
}

func main() {
	name := "Maruf"
	age := 22
	fmt.Println(name)
	fmt.Println(age)

	var a int = 10
	var b int = 20

	var sum int = a + b
	fmt.Println(sum, name, age)
	fmt.Printf("Name: %s Age: %d\n", name, age)

	if age >= 18 {
		fmt.Println("Adult")
	} else {
		fmt.Println("Minor")
	}

	for i := 0; i < 5; i++ {
		fmt.Print(i)
	}

	i := 1
	for i <= 5 {
		fmt.Println(i)
		i++
	}

	fmt.Println(add(5, 5))

	num, str := getValues()
	fmt.Println(num, str)

	// var arr [5]int
	arr := [5]int{1, 2, 3, 4, 5}

	for i := 0; i < len(arr); i++ {
		fmt.Println(arr[i])
	}

	dyarr := []int{1, 2, 3, 4, 5}

	dyarr = append(dyarr, 10)

	for i := 0; i < len(dyarr); i++ {
		fmt.Println(dyarr[i])
	}

	var result, remainder, err = intDiv(5, 0)

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Printf("The result of the integer division is %v with remainder %v\n", result, remainder)
	}

	fmt.Println(arr[1:3])

	rarr := [...]int32{1, 2, 3}
	fmt.Print(rarr)

	var intSlice []int32 = []int32{4, 5, 6}
	intSlice = append(intSlice, 10)
	intSlice = append(intSlice, 20)

	fmt.Println(intSlice)
}
