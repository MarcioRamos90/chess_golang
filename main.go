package main

import (
	"chess/server"
	"log"
)

func main() {
	s := server.NewServer()
	log.Fatal(s.Start(":8080"))
}
