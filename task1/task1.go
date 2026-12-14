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

func IsPerfect(n int) bool {
	sum := 1
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			sum += i

			if i != n/i {
				sum += n / i
			}
		}
	}
	return sum == n
}

func IsArmstrong(n int) bool {
	orig := n
	temp := n
	digits := 0

	for temp > 0 {
		digits++
		temp /= 10
	}

	if orig == 0 {
		digits = 1
	}

	temp = orig
	sum := 0

	for temp > 0 {
		digit := temp % 10

		power := 1
		for i := 0; i < digits; i++ {
			power *= digit
		}

		sum += power
		temp /= 10
	}

	return sum == orig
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

	for n := 1; n <= 10000; n++ {
		if IsPerfect(n) {
			fmt.Println(n)
		}
	}

	for n := 1; n <= 10000; n++ {
		if IsArmstrong(n) {
			fmt.Println(n)
		}
	}
}
