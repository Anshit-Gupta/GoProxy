package balancer

import (
	"net/http"
	"time"
	"log"
	
)


func HealthCheck(){
	ticker:=time.NewTicker(5*time.Second)
	defer ticker.Stop()
    checkBackend()
	for range ticker.C{
		checkBackend()
	}
}

func checkBackend(){
   //actually check by sending a get req

   client := &http.Client{
    Timeout: 2 * time.Second, //why?
   }
   for i:=0;i<len(backends);i++{
	resp, err := client.Get(backends[i].Url + "/health") //why client and not just http.Get? 
   
   
	healthy := err == nil && resp.StatusCode == http.StatusOK
	log.Printf("[HEALTH] Backend: %s | Healthy: %t | Error: %v",
    backends[i].Url, healthy, err)
	mu.Lock()
	backends[i].Health =healthy  //why not defer mu.unlock?? 
	mu.Unlock()

	if err == nil {
    resp.Body.Close()
    }
	
   }
   

}