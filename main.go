package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	target := "https://www.google.com"

	fmt.Println("ApiCraft Engine Starting...")

	start := time.Now()
	resp, err := http.Get(target)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	duration := time.Since(start)
	fmt.Printf("✅ Success! Target: %s | Status: %d | Time: %v\n", target, resp.StatusCode, duration)
}