package main

import (
	"fmt"
	"time"
)

func main(){
	results := make(chan int)

	go func(){
		time.Sleep(6 * time.Second)	
		results <- 42
	}()

	select {
	case result := <-results:
		fmt.Println(result)
	case <-time.After(5 * time.Second):
		fmt.Println("timed out")
	}
	fmt.Println("main done.")
}
