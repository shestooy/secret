package main

import (
	"secret/internal/transport/server"
)

func main() {
	err := server.Start()
	if err != nil {
		panic(err)
	}
}
