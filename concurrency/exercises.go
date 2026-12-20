package main

import (
	"fmt"
	"time"
	"sync"
	"math/rand/v2"
)

func exercise1(wg *sync.WaitGroup){
	wg.Add(1)

	go func(){
		defer wg.Done()
		time.Sleep(5 * time.Second)
		fmt.Println("work done")
	}()	
}

func exercise2(wg *sync.WaitGroup){
	wg.Add(1)

	go func(){
		defer wg.Done()
		fmt.Printf("random: %d\n", rand.N(100))
		time.Sleep(3 * time.Second)
		fmt.Print("work done. ")
	}()	
}

func exercise3(wg *sync.WaitGroup){

	for i := range 10 {
		wg.Add(1)
		go func(){
			time.Sleep(rand.N(10 * time.Second))
			fmt.Printf("workd %d done. ", i+1)
			wg.Done()
		}()
	}
}

func main(){
	var wg sync.WaitGroup

	exercise3(&wg)

	wg.Wait()
	fmt.Println("main done")
}
