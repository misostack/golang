package main

import (
	"fmt"
	"math/cmplx"
	"strings"
)

const PI = 3.14159

func logError(err error) {
	if err != nil {
		fmt.Println("Error reading input:", err)
	}
}

const size = 10000

func main() {
	// Basic Data Types
	var (
		firstName string     = "John"
		lastName  string     = "Doe"
		bornYear  int        = 1980
		height    float64    = 5.9
		isStudent bool       = false
		firstChar rune       = 'J'
		lastChar  byte       = 'D'
		avatar    complex128 = cmplx.Sqrt(-5 + 12i)
	)
	fmt.Printf("Name: %s %s\n", firstName, lastName)
	fmt.Printf("Born Year: %d\n", bornYear)
	fmt.Printf("Height: %.2f\n", height)
	fmt.Printf("Is Student: %t\n", isStudent)
	fmt.Printf("First Character: %c\n", firstChar)
	fmt.Printf("Last Character: %c\n", lastChar)
	fmt.Printf("Avatar: %.2f + %.2fi\n", real(avatar), imag(avatar))
	// Associative Data Types
	fmt.Printf("The value of PI is: %.5f\n", PI)
	// Array with static size
	var primes [5]int = [5]int{2, 3, 5, 7, 11}
	fmt.Printf("The first 5 prime numbers %v\n", primes)
	// let's find a middle prime number
	middleIndex := len(primes) / 2
	fmt.Printf("The middle prime number is: %d\n", primes[middleIndex])
	// let's sort this primes array in descending order
	for i := 0; i < len(primes); i++ {
		max_idx := i
		for j := i + 1; j < len(primes); j++ {
			if primes[j] > primes[max_idx] {
				max_idx = j
			}
		}
		// Swap the found maximum element with the first element
		primes[i], primes[max_idx] = primes[max_idx], primes[i]
	}

	fmt.Printf("The sorted prime numbers in descending order: %v\n", primes)

	// dynamic sized array (slice)
	var fibonacci []int = []int{}
	fibonacci = append(fibonacci, 0, 1)
	for i := len(fibonacci) - 2; i <= 5; i++ {
		next := fibonacci[i] + fibonacci[i+1]
		fibonacci = append(fibonacci, next)
	}
	fmt.Printf("The first %d Fibonacci numbers: %v\n", len(fibonacci), fibonacci)

	// we have a basket of fruits, group 3 fruits in a basket and give them for children
	var fruits = []string{
		"Apple",
		"Apricot", // qua mo
		"Avocado",
		"Banana",
		"Blackberry", // mam xoi den
		"Blueberry",  // viet quat xanh
		"Cherry",
		"Cantaloupe",     // dua luoi
		"Dragonfruit",    // thanh long
		"Date",           // cha la
		"Durian",         // sau rieng
		"Elderberry",     // qua sam
		"Fig",            // qua sung
		"Grape",          // nho
		"Grapefruit",     // buoi chum
		"Guava",          // oi
		"Honeydew melon", // dua gang
		"Jackfruit",      // mit
		"Lemon",          // chanh vang
		"Lime",           // chanh xanh
		"Mango",          // xoai
		"Mangosteen",     // mang cut
		"Mulberry",       // qua dau tam
		"Olive",          // qua o liu
		"Orange",         // cam
		"Papaya",         // du du
		"Passionfruit",   // chanh day
		"Peach",          // dao
		"Pear",           // le
		"Pineapple",      // dua
		"Plum",           // man ha noi
		"Pomegranate",    // luu
		"Rambutan",       // chom chom
		"Raspberry",      // qua mam xoi
		"Starfruit",      // qua khe
		"Strawberry",     // dau tay
		"Tamarind",       // qua me
		"Tangerine",      // qua quyt
		"Tomato",         // ca chua
		"Watermelon",     // dua hau
		"Waxapple",       // man (roi)
	}
	const basketSize = 3
	numberOfBaskets := len(fruits) / basketSize
	lastBasketSize := len(fruits) % basketSize
	if len(fruits)%basketSize != 0 {
		numberOfBaskets++
	}
	for i := 0; i < numberOfBaskets; i++ {
		var start, end int
		if i == numberOfBaskets-1 && lastBasketSize != 0 {
			start, end = i*basketSize, i*basketSize+lastBasketSize
		} else {
			start, end = i*basketSize, i*basketSize+basketSize
		}

		fmt.Printf("Basket %d: %v\n", i+1, fruits[start:end])
	}

	var numbers []int = make([]int, 0, 10)
	fmt.Printf("Initial length: %d, capacity: %d\n", len(numbers), cap(numbers))

	var caroBoard [][]string = make([][]string, 3)
	for i := 0; i < 3; i++ {
		caroBoard[i] = make([]string, 3)
	}
	var symbols = []string{"X", "O", "_"}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			// caroBoard[i][j] = fmt.Sprintf("(%d,%d)", i, j)
			caroBoard[i][j] = symbols[(i+j)%3] // just for fun, fill the board with X, O, and dashes
		}
	}
	fmt.Println("Caro Board:")
	// for i := 0; i < 3; i++ {
	// 	fmt.Println(caroBoard[i])
	// }
	for i := 0; i < len(caroBoard); i++ {
		fmt.Printf("%s\n", strings.Join(caroBoard[i], " "))
	}

	return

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
