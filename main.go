package main

import (
	"fmt"
	"log"
	"net/http"

	"uploadsystem/routes"
)

func main() {
	r := routes.SetupRoutes()

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
