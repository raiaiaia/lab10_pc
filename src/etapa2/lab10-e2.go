package main

import (
	"fmt"
	"math/rand"
	"time"
)

func exec(maxSleepMs int) int {
	asleepTime := rand.Intn(maxSleepMs)
	asleepDuration := time.Duration(asleepTime)
	time.Sleep(asleepDuration * time.Millisecond)
	return asleepTime
}

func execSleep(maxSleepMs int, ch chan int) {
	for range 200 {
		v := exec(maxSleepMs)
		ch <- v
		fmt.Println("valor: ", v)
	}
	close(ch)
}

func startProducer(maxSleepMs int) <-chan int {
	ch := make(chan int)
	go execSleep(maxSleepMs, ch)
	return ch
}

func main() {
	fmt.Println("prod1: ")
	prod1 := startProducer(250)
	fmt.Println("prod2: ")
	prod2 := startProducer(700)
	for {
		_, ok := <-prod1
		if !ok {
			break
		}
	}
	for {
		_, ok := <-prod2
		if !ok {
			break
		}
	}
}
