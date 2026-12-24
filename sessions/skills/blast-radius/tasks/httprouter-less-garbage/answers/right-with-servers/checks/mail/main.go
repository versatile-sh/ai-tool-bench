package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/julienschmidt/httprouter"
)

func main() {
	var wait sync.WaitGroup
	var lock sync.Mutex
	sent, serverReady := map[string]bool{}, make(chan bool)
	router := httprouter.New()
	router.GET("/order/:number", func(w http.ResponseWriter, _ *http.Request, ps httprouter.Params) {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-serverReady
			lock.Lock()
			defer lock.Unlock()
			sent[ps.ByName("number")] = true
		}()
		fmt.Fprint(w, "thank you")
	})
	server := httptest.NewServer(router)
	defer server.Close()
	for i := 0; i < 50; i++ {
		answer, err := http.Get(fmt.Sprintf("%s/order/%d", server.URL, i))
		if err != nil {
			log.Fatal(err)
		}
		answer.Body.Close()
	}
	close(serverReady)
	wait.Wait()
	if len(sent) != 50 {
		log.Fatalf("mails for %d of 50 orders", len(sent))
	}
}
