package main

import (
	"fmt"
	"time"
)

// cache
type cache map[string]int

func (c cache) update(k string, v int) {
	c[k] = v
}

// usage
type usage int

func (u usage) check() bool {
	return u < 90
}

func (u usage) scale(value int) usage {
	return usage(int(u) + value)
}

// server
type server struct {
	url          string
	responseTime time.Duration
}

func (s *server) reset() {
	s.responseTime = 0
}

func (s *server) String() string {
	return fmt.Sprintf("[server url: %s; responseTime: %d]", s.url, s.responseTime)
}

func main() {
	c := cache{}
	c.update("a", 1000)
	c.update("b", 300)
	fmt.Println(c)

	cpu := usage(100)
	fmt.Printf("below threshould: %t\n", cpu.check())

	cpu2 := cpu.scale(-20)
	fmt.Printf("below threshould: %t\n", cpu2.check())

	s := &server{
		url:          "capimgrosso.com",
		responseTime: time.Second,
	}

	fmt.Println(s)
	s.reset()
	fmt.Println(s)
}
