package main

import (
    "fmt"
    "net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprintf(w, `{"message":"Halo dari Golang"}`)
}

func main() {
    http.HandleFunc("/", handler)

    fmt.Println("Server Golang di http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
