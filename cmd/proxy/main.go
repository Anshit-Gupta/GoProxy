package main

import (
	"flag"
	"github.com/Anshit-Gupta/GoProxy/internal/balancer"
	"github.com/Anshit-Gupta/GoProxy/internal/proxy"
	"log"
	"net/http"
	"strings"
)

func main() {
	port := flag.String("port", ":8080", "port to listen on")
	backendFlag := flag.String("urls", "http://localhost:8081,http://localhost:8082,http://localhost:8083", "Backends to serve request ")
	flag.Parse()
	//edge case
	if strings.TrimSpace(*backendFlag) == "" {
		log.Fatal("At least one backend URL is required")
	}
	urls := strings.Split(*backendFlag, ",")
	balancer.Init(urls)
	http.HandleFunc("/", proxy.HandleRequest)
	go balancer.HealthCheck()
	err := http.ListenAndServe(*port, nil)
	if err != nil {
		log.Fatal("Failed to start proxy: ", err)
	}
}
