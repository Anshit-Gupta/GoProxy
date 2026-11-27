package main

import (
	
	"net/http"
    "log"
	"github.com/Anshit-Gupta/GoProxy/internal/proxy"
)



func main(){
   http.HandleFunc("/",proxy.HandleRequest)
    err:= http.ListenAndServe(":8080",nil) 
  if err!=nil{
		log.Fatal("failed to connect to backend") 
	} 
} 