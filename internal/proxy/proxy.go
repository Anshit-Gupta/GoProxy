package proxy

import (
	"io"
	"net/http"

	"github.com/Anshit-Gupta/GoProxy/internal/balancer"
)

func HandleRequest(w http.ResponseWriter , r *http.Request){

	backend,healthy:=balancer.Next()
	if !healthy{
      http.Error(w ,"No healthy backends availabe ",http.StatusServiceUnavailable)
         return
	}
	 
     req,err:=http.NewRequest(r.Method,backend.Url+ r.URL.RequestURI(),r.Body)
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

