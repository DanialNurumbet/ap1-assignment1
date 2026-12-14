package main

import "fmt"

func Factorize(n int) string{
	if n<=2{
		fmt.Println(n, " has no prime factors")
	}
	
	for p := 2; p*p<=n; p++{
		if n%p==0{

		}
	}
}