package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"github.com/Anshit-Gupta/GoProxy/internal/balancer"
)

func TestProxyForwarding(t *testing.T){
	//creating a backend server , go assign it port automatically 
	backend := httptest.NewServer(http.HandlerFunc(
    func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello from backend"))
    },
   ))

   defer backend.Close() 
   balancer.Init([]string{backend.URL}) 

   req := httptest.NewRequest("GET", "/hello", nil)
   rec := httptest.NewRecorder()

   HandleRequest(rec, req)
   if rec.Body.String() != "Hello from backend" {
    t.Fatal("Incorrect response from proxy")
  }

  if rec.Code != http.StatusOK {
    t.Errorf("Expected status 200, got %d", rec.Code)
  }
}