package main

import "fmt"

func Factorize(n int) string {
	var answer string

	if n < 2 {
		answer += fmt.Sprint(n, " has no prime factors")
	}

	for p := 2; p*p <= n; p++ {

		count := 0
		for n%p == 0 {
			count++
			n /= p
		}

		if count > 0 {
			if answer != "" {
				answer += " * "
			}

			answer += fmt.Sprint(p)
			if count > 1 {
				answer += fmt.Sprint("^", count)
			}
		}
	}
	if n > 1 {
		if answer != "" {
			answer += fmt.Sprint(" * ")
		}
		answer += fmt.Sprint(n)
	}

	return answer
}

func main() {
	n1 := 360
	n2 := 97
	n3 := 1001
	n4 := 1024
	n5 := 1
	fmt.Println(n1, " = ", Factorize(n1))
	fmt.Println(n2, " = ", Factorize(n2))
	fmt.Println(n3, " = ", Factorize(n3))
	fmt.Println(n4, " = ", Factorize(n4))
	fmt.Println(n5, " = ", Factorize(n5))
}
