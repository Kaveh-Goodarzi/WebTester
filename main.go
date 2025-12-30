package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	startTime := time.Now()
	file, err := os.Open("websites.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()


	scanner := bufio.NewScanner(file)

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	for scanner.Scan() {
		wg.Add(1)
		go getWebsite(client, scanner.Text(), &wg)
	}

	wg.Wait()
	fmt.Println("total time: ", time.Since(startTime))
}

func getWebsite(client *http.Client, website string, wg *sync.WaitGroup) {
	defer wg.Done()
	res, err := client.Get(website)
	if err != nil {
		fmt.Printf("%s is down! Error: %s\n", website, err)
		return
	}
	defer res.Body.Close()

	fmt.Printf("[%d] %s is up\n", res.StatusCode, website)
}