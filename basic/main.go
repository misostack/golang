package main

import "fmt"

const PI = 3.14159

func logError(err error) {
	if err != nil {
		fmt.Println("Error reading input:", err)
	}
}

func main() {
	fmt.Println("Hello, What's your name?")
	var name string
	_, err := fmt.Scanln(&name)
	if err != nil {
		logError(err)
		return
	}
	fmt.Printf("Hello, %s!\n", name)
	fmt.Println("How old are your?")
	var age int
	_, err = fmt.Scanln(&age)
	if err != nil {
		logError(err)
		return
	}
	fmt.Printf("You are %d years old.\n", age)
	fmt.Println("What is PI value?")
	var pi float64
	_, err = fmt.Scanln(&pi)
	if err != nil {
		logError(err)
		return
	}
	fmt.Printf("PI value is %.2f\n", pi)
}
