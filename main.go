package main

import (
	"fmt"
	"math/rand"
)

func generator(data, signal chan int) {
	for {
		select {
		case data <- rand.Intn(100):
		case <-signal:
			return
		}
	}
}

func transformer(g_data, t_data, signal chan int) {
	for {
		select {
		case d := <-g_data:
			t_data <- d * d
		case <-signal:
			return
		}
	}
}

func main() {
	g_data := make(chan int)
	t_data := make(chan int)
	signal := make(chan int)

	go generator(g_data, signal)
	go transformer(g_data, t_data, signal)

	for range 10 {
		fmt.Printf("%d\n", <-t_data)
	}
	signal <- 0
}
