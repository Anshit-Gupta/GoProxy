package proxy

import (
	"io"
	"net/http"

	"github.com/Anshit-Gupta/GoProxy/internal/balancer"
)

func HandleRequest(w http.ResponseWriter , r *http.Request){

	backend:=balancer.Next()
	 
     req,err:=http.NewRequest(r.Method,backend+ r.URL.RequestURI(),r.Body)
	 if err!=nil{
         http.Error(w ,"Bad Request",http.StatusBadRequest)
         return
	 }

	 resp,err:=http.DefaultClient.Do(req)
	  if err!=nil{
         http.Error(w ,"Bad Gateway",http.StatusBadGateway)
         return
	 }
    defer resp.Body.Close()


	w.WriteHeader(resp.StatusCode)
	io.Copy(w,resp.Body)
}

