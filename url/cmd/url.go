package main

import (
	"fmt"
	"log"
	"github.com/francisco-filho/gobyexample/url"
)

func main(){
	uri, err := url.Parse("https://github.com/francisco-filho")

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Scheme", uri.Scheme)
	fmt.Println("Host", uri.Host)
	fmt.Println("Path", uri.Path)
	fmt.Println(uri)
}
