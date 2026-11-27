package main

import (
	"fmt"
	"log"
	"net/http"
	"flag"
)

func handler( w http.ResponseWriter , r *http.Request){
fmt.Fprint(w,r.Method)
fmt.Fprint(w,r.Host)
fmt.Fprint(w,r.URL.Path)
fmt.Fprint(w,r.URL.RawQuery)  
}


func main(){
   port := flag.String("port",":8081","port to listen on")

   flag.Parse()

	http.HandleFunc("/",handler)
	fmt.Printf("backend running on port %v \n",*port) 
	err := http.ListenAndServe(*port,nil)
	if err != nil {
    log.Fatal(err)
    }
	  
}

