package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestHandleGetUser(t *testing.T) {

	server := NewServer()
	ts := httptest.NewServer(http.HandlerFunc(server.GetUserById))

	reqNumer := 1000

	wg := sync.WaitGroup{}

	for i := 0; i < reqNumer; i++ {
		wg.Add(1)
		go func(i int) {
			id := i%100 + 1
			url := fmt.Sprintf("%s?id=%d", ts.URL, id)
			resq, err := http.Get(url)

			if err != nil {
				t.Errorf("Error making request: %v", err)
			}

			user := &User{}
			if err := json.NewDecoder(resq.Body).Decode(&user); err != nil {
				t.Errorf("Error decoding response: %v", err)
			}
			fmt.Printf("%+v\n", user)
			wg.Done()
		}(i)

		time.Sleep(time.Millisecond)
	}

	wg.Wait()

	fmt.Printf("Number of db hits: %d\n", server.dbhit)

}
