package balancer

import (
	"sync"
)

var current int = 0

type Backend struct {
	Url    string
	Health bool
}

var backends = []Backend{}

var mu sync.Mutex

func Init(urls []string) {
	backends = []Backend{}
    current = -1

	for _, url := range urls {
		backends = append(backends, Backend{
			Url:    url,
			Health: true,
		})
	}
}
func Next() (Backend, bool) {

	mu.Lock()
	defer mu.Unlock()
	 if len(backends) == 0 {
        return Backend{}, false
    }   //for edge cases when backends=0 so we cant do %
	current = (current + 1) % len(backends)
	count := 0
	for backends[current].Health == false && count < len(backends) {
		current = (current + 1) % len(backends)
		count++
	}

	if backends[current].Health {
		return backends[current], true
	} else {
		return Backend{}, false
	}

}
