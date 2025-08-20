package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	fmt.Println("Hello")
	http.HandleFunc("GET /check", getHandlerFunc)
	fmt.Println("Listening to port 8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
	fmt.Println("After listener")
}

func getHandlerFunc(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()
	fmt.Println("Received GET request")
	fmt.Println(string(body))

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Recived check\n"))
}
