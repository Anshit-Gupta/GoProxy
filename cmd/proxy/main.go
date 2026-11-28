package main

import (
	"log"
	"net/http"

	"github.com/Anshit-Gupta/GoProxy/internal/balancer"
	"github.com/Anshit-Gupta/GoProxy/internal/proxy"
)

func main() {
	http.HandleFunc("/", proxy.HandleRequest)
	go balancer.HealthCheck()
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("failed to connect to backend")
	}
}
