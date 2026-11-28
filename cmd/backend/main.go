package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, r.Method)
	fmt.Fprint(w, r.Host)
	fmt.Fprint(w, r.URL.Path)
	fmt.Fprint(w, r.URL.RawQuery)
}

func health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	port := flag.String("port", ":8081", "port to listen on")

	flag.Parse()

	http.HandleFunc("/", handler)
	http.HandleFunc("/health", health)
	fmt.Printf("backend running on port %v \n", *port)

	err := http.ListenAndServe(*port, nil)
	if err != nil {
		log.Fatal(err)
	}

}
