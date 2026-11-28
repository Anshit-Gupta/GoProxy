package proxy

import (
	"github.com/Anshit-Gupta/GoProxy/internal/balancer"
	"io"
	"net/http"
	"time"
)

var Client = &http.Client{
	Timeout: 10 * time.Second, //why?
}

func HandleRequest(w http.ResponseWriter, r *http.Request) {

	backend, healthy := balancer.Next()
	if !healthy {
		http.Error(w, "No healthy backends availabe ", http.StatusServiceUnavailable)
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), r.Method, backend.Url+r.URL.RequestURI(), r.Body)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	//copy req headers
	req.Header = r.Header.Clone()
	resp, err := Client.Do(req)
	if err != nil {
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	//header forwarding

	//copy resonse headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	//write status code
	w.WriteHeader(resp.StatusCode)
	//copy response body
	io.Copy(w, resp.Body)
}
