package balancer

import(
	"sync"
)

var current int =0   
var backends=[]string{
		"http://localhost:8081",
        "http://localhost:8082",
        "http://localhost:8083",
}
var mu sync.Mutex
func Next()string{
	

	mu.Lock()
	defer mu.Unlock()
	current=(current+1)% len(backends)

	return backends[current]
}