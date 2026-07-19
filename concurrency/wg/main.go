package main

import (
	"fmt"
	"net/http"
	"sync"
)

var wg sync.WaitGroup
var mut sync.Mutex

func main() {
	websiteList := []string{
		"https://google.com",
		"https://github.com",
		"https://ekilie.com",
		"https://ekilie.cloud",
	}

	for _, web := range websiteList {
		go getStatusCode(web)
		wg.Add(1);
	}

	wg.Wait()
}

func getStatusCode(url string) {
	defer wg.Done()
	res, err := http.Get(url)
	if err != nil {
		fmt.Println("Some error occured")
	} else {
		mut.Lock()
		// do something here
		mut.Unlock() 
		fmt.Printf("status code %d for %s\n", res.StatusCode, url)
	}

}
