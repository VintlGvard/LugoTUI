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
	preview := s.frame()
	if err := s.resize(40); err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]frame{"preview": preview, "compact": s.frame()}); err != nil {
		log.Fatal(err)
	}
}
