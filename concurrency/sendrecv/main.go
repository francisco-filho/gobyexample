package main

import (
	"fmt"
	"time"
	"math/rand/v2"
)

func calculate() int {
	t := rand.N(3) +1
	time.Sleep(time.Duration(t) * time.Second)
	fmt.Print(".")
	return 1
}

func main(){

	results := make(chan int)

	for range 42 {
		go func(){ results <- calculate() }()
	}

	total := 0
	for range 42 {
		total += <- results
	}

	fmt.Println("the meaning of life is", total)
}
