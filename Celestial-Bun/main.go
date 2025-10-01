package main

import (
	"celestial-bun/pkg/cmd"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().Unix())
	cmd.Execute()
}
