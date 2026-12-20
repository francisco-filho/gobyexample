package main

import "fmt"
import "sync"

func main(){
	var sg sync.WaitGroup

	wait := make(chan struct{})
	stop := make(chan struct{})

	for range 10 {
		sg.Go(func(){
			select {
			case <-wait:
			case <-stop:
				fmt.Print("stopped.")
				return
			}
			fmt.Print("Go!")
		})
	}

	close(wait)

	sg.Wait()
	fmt.Println("main done.")
}
