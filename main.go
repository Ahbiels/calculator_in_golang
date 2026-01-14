package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var operations = []string{"+", "-", "*", "/"}
// var priority_operations = 


func calculator(calculation string) (int, error) {
	if !strings.Contains(calculation, "+") &&
		!strings.Contains(calculation, "-") &&
		!strings.Contains(calculation, "/") &&
		!strings.Contains(calculation, "*") {
		return 0, errors.New("WARNING: Invalid Operation")
	}
	var calculation_slice []string
	var chars string
	var jump bool
	var result float64

	for index, char := range calculation {
		for _, value := range operations {
			if string(char) == value {
				calculation_slice = append(calculation_slice, chars)
				calculation_slice = append(calculation_slice, value)
				jump = true
				chars = ""
			}
		}
		if !jump {
			chars += string(char)
		} else {
			jump = false
		}
		if len(strings.Split(calculation, "")) == index+1 {
			calculation_slice = append(calculation_slice, chars)
		}
	}

	for i := 0; i<len(calculation_slice); i++ {
		if calculation_slice[i] == "*" || calculation_slice[i] == "/" {
			first_value, _ := strconv.Atoi(calculation_slice[i-1:i+2][0])
			second_value, _ := strconv.Atoi(calculation_slice[i-1:i+2][2])

			switch calculation_slice[i] {
			case "*":
				result = float64(first_value * second_value)
			case "/":
				result = float64(first_value) / float64(second_value)
			}

			begin := calculation_slice[0:i-1]
			end := calculation_slice[i+2:]

			calculation_slice = append(begin, strconv.FormatFloat(result, 'f', -1, 32))
			calculation_slice = append(calculation_slice, end...)

			i = 0
		}
	}

	for i := 0; i<len(calculation_slice); i++ {
		if calculation_slice[i] == "+" || calculation_slice[i] == "-" {
			first_value, _ := strconv.Atoi(calculation_slice[i-1:i+2][0])
			second_value, _ := strconv.Atoi(calculation_slice[i-1:i+2][2])

			switch calculation_slice[i] {
			case "+":
				result = float64(first_value + second_value)
			case "-":
				result = float64(first_value) - float64(second_value)
			}

			begin := calculation_slice[0:i-1]
			end := calculation_slice[i+2:]

			calculation_slice = append(begin, strconv.FormatFloat(result, 'f', -1, 32))
			calculation_slice = append(calculation_slice, end...)

			i = 0
		}
	}

	fmt.Println(calculation_slice)

	return 0, nil
}

func main() {
	var input string
	for {
		fmt.Printf(": ")
		fmt.Scanln(&input)
		result, err := calculator(input)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(result)
		}
	}
}