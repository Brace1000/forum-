package main

import (
	"fmt"
	"log"
	"net/http"

	"forum/models"
	"forum/routes"
)

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	db := models.InitDB()
	defer db.Close()

	http.HandleFunc("/register", routes.RegisterHandler(db))
	http.HandleFunc("/login", routes.LoginHandler(db))

	fmt.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}