package main

import "fmt"
import "sync"

func main() {
	var sg sync.WaitGroup

	wait := make(chan struct{})

	for range 10 {
		sg.Go(func() {
			<-wait
			fmt.Print("go!")
		})
	}

	close(wait)

	sg.Wait()
}
