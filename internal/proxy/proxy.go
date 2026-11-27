package proxy

import (
	"io"
	"net/http"
	
)

func HandleRequest(w http.ResponseWriter , r *http.Request){
	 
     req,err:=http.NewRequest(r.Method,"http://localhost:8081"+ r.URL.RequestURI(),r.Body)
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

