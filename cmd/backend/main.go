package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler( w http.ResponseWriter , r *http.Request){
fmt.Fprint(w,r.Method)
fmt.Fprint(w,r.Host)
fmt.Fprint(w,r.URL.Path)
fmt.Fprint(w,r.URL.RawQuery)  
}


func main(){
	http.HandleFunc("/",handler)
	err := http.ListenAndServe(":8081",nil)
	if err!=nil{
		log.Fatal("failed to connect to backend") 
	}   
}

