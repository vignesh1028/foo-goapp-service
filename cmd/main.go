package main

import (
	"fmt"
	"log"
	"net/http"
	"foo-goapp/pkg"
)

func main() {
	http.HandleFunc("/items", pkg.ItemsHandler) // GET, POST
	http.HandleFunc("/item/", pkg.ItemHandler)  // PUT, DELETE

	fmt.Println("Server running on port 8088 🚀")
	log.Fatal(http.ListenAndServe(":8088", nil))
}
