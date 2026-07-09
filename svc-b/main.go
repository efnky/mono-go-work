package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "mono-go-work/svc-b up\n")
	})
	fmt.Println("svc-b listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}
