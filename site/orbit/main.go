package main

import (
	"encoding/json"
	"log"
	"os"
)

var serve = capture

func main() {
	serve()
}

func capture() {
	source, err := os.ReadFile("../examples/orbit/relay.lua")
	if err != nil {
		log.Fatal(err)
	}
	s, err := start(string(source))
	if err != nil {
		log.Fatal(err)
	}
	defer s.close()
	if err := json.NewEncoder(os.Stdout).Encode(s.frame()); err != nil {
		log.Fatal(err)
	}
}
