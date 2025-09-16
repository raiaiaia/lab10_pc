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
	}
	close(ch)
}

func startProducer(maxSleepMs int) <-chan int {
	ch := make(chan int)
	go execSleep(maxSleepMs, ch)
	return ch
}

func main() {
	prod1 := startProducer(250)
	prod2 := startProducer(700)
	ok_prod1 := true
	ok_prod2 := true

	for ok_prod1 || ok_prod2 {
		select {
		case x, ok := <-prod1:
			if !ok {
				ok_prod1 = false
				break
			}
			fmt.Println("[ prod1 ]: ", x)
		case x, ok := <-prod2:
			if !ok {
				ok_prod2 = false
				break
			}
			fmt.Println("[ prod2 ]: ", x)
		case <-time.After(500 * time.Millisecond):
			fmt.Println("timeout")
		}

	}
}
