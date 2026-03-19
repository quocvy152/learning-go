package main

import (
	"errors" 
	"fmt"
)

func doSomething() error {
	fmt.Println("Do something...!")
	return nil
}

func sum(a, b int) int {
	return a + b
}

func divide(a, b float64) (float64, error) {
	if (b == 0) {
		return 0, errors.New("Cannot divide for zero")
	}

	return a / b, nil
}

func getRectProps (a, b float64) (area, perimeter float64) {
	area = a * b
	perimeter = (a + b) * 2
	return
}

func isEven (num int) bool {
	if (num % 2 == 0) {
		return true
	} else {
		return false
	} 
}

func main() {
	var a int = 10
	b := "Vy Pham"
	isActive := true 
	
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(isActive)

	age := 18

	if (age >= 18) {
		fmt.Println("Adult");
	} else {
		fmt.Println("Kid");
	}

	fmt.Println("Go run successfully!")

	if err := doSomething(); err != nil {
		fmt.Println("Có lỗi rồi:", err)
	} else {
		fmt.Println("Mọi thứ ổn áp! Biến err vẫn tồn tại ở đây nhưng nó là nil.")
	}

	resultDivide, errDivide := divide(3.2, 0)
	
	if (errDivide != nil) {
		fmt.Println("Errors: ", errDivide)
 	} else {
		fmt.Println("Result divied: ", resultDivide)
	}

	area, perimeter := getRectProps(4, 6)

	fmt.Println("Area: ", area)
	fmt.Println("Perimeter: ", perimeter)

	resultCheckEven := isEven(6)
	fmt.Println("Result Even: ", resultCheckEven)
}