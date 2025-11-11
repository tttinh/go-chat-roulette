package main

import (
	"github.com/tinhtt/go-chat-roulette/internal"
)

const (
	httpAddress = "localhost:4000"
	tcpAddress  = "localhost:4001"
)

func main() {
	internal.RunHTTP(httpAddress)
}
