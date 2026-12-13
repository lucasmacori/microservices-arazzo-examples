package main

import (
	"log"
	"github.com/lucasmacori/microservices-arazzo-examples/internal/api"
)

func main() { log.Fatal(api.Listen("catalog", "8081")) }
