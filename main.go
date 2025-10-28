package main

import (
	"log"
	"net/http"

	"github.com/afdhali/golang-web-ssr/config"
	"github.com/afdhali/golang-web-ssr/handlers"
)

func main() {
	// Inisialisasi database connection
	db := config.GetDatabase()
	defer config.CloseDatabase(db)

	// Inisialisasi handler dengan dependency injection database
	userHandler := handlers.NewUserHandler(db)

	// Setup routes
	mux := http.NewServeMux()
	
	// Route untuk list users (READ ALL)
	mux.HandleFunc("/users", userHandler.ListUsers)
	
	// Route untuk form create user (GET)
	mux.HandleFunc("/users/create", userHandler.CreateUserForm)
	
	// Route untuk proses create user (POST)
	mux.HandleFunc("/users/store", userHandler.CreateUser)
	
	// Route untuk form edit user (GET)
	mux.HandleFunc("/users/edit", userHandler.EditUserForm)
	
	// Route untuk proses update user (POST)
	mux.HandleFunc("/users/update", userHandler.UpdateUser)
	
	// Route untuk delete user (GET)
	mux.HandleFunc("/users/delete", userHandler.DeleteUser)

	// Redirect root ke /users
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/users", http.StatusSeeOther)
	})

	// Start server
	log.Println("Server started at http://localhost:5050")
	log.Fatal(http.ListenAndServe(":5050", mux))
}
