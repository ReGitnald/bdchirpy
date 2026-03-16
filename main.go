package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Initialize the application
	fmt.Println("Hold on, initializing the application...")
	servm := http.NewServeMux()
	serverstruct := http.Server{}
	serverstruct.Handler = servm
	serverstruct.Addr = ":8080"
	servm.Handle("/", http.FileServer(http.Dir(".")))
	//Start the server
	fmt.Println("Starting the server...")
	err := serverstruct.ListenAndServe()
	if err != nil {
		fmt.Printf("Error starting the server: %v", err)
	}
}
