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

func main() {
	fmt.Println(exec(10))
}
