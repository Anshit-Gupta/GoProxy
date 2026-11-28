package balancer

import(
	"sync"
	
)

var current int =0  

type Backend struct{
	Url string
	Health bool 

}
var backends=[]Backend{
		{"http://localhost:8081",true},
         {"http://localhost:8082", true},
    {"http://localhost:8083", true},
}
var mu sync.Mutex
func Next()(Backend,bool){
	

	mu.Lock()
	defer mu.Unlock()
	current=(current+1)% len(backends)
	count:=0
	for backends[current].Health == false && count<len(backends) {
       current=(current+1)% len(backends)
	   count++
	}

	if backends[current].Health{
       return backends[current],true
	}else{
		return Backend{},false 
	}

	
}