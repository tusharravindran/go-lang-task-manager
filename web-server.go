package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// User represents a user in our system
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Response represents a standard API response
type Response struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Simple in-memory store for users
var users = []User{
	{ID: 1, Name: "John Doe", Email: "john@example.com"},
	{ID: 2, Name: "Jane Smith", Email: "jane@example.com"},
	{ID: 3, Name: "Bob Johnson", Email: "bob@example.com"},
}

// homeHandler handles requests to the root endpoint
func homeHandler(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Message: "Welcome to Go Web Server Demo! 🚀",
		Data: map[string]string{
			"version":   "1.0.0",
			"timestamp": time.Now().Format(time.RFC3339),
			"endpoints": "/users, /health, /about",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// usersHandler handles requests to /users endpoint
func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getUsersHandler(w, r)
	case "POST":
		createUserHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// getUsersHandler returns all users
func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Message: "Users retrieved successfully",
		Data:    users,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// createUserHandler creates a new user
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	var newUser User

	// Decode JSON request body
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		response := Response{
			Message: "Invalid JSON",
			Error:   err.Error(),
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(response)
		return
	}

	// Assign a new ID
	newUser.ID = len(users) + 1
	users = append(users, newUser)

	response := Response{
		Message: "User created successfully",
		Data:    newUser,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// healthHandler handles health check requests
func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Message: "Server is healthy! ✅",
		Data: map[string]interface{}{
			"status":    "OK",
			"timestamp": time.Now().Format(time.RFC3339),
			"uptime":    "Since server start",
			"users":     len(users),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// aboutHandler provides information about the API
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Message: "Go Web Server Demo API",
		Data: map[string]interface{}{
			"description": "A simple REST API built with Go standard library",
			"version":     "1.0.0",
			"author":      "Go Developer",
			"endpoints": map[string]string{
				"GET /":        "Welcome message",
				"GET /users":   "Get all users",
				"POST /users":  "Create a new user",
				"GET /health":  "Health check",
				"GET /about":   "API information",
			},
			"example_user": map[string]interface{}{
				"name":  "John Doe",
				"email": "john@example.com",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Call the next handler
		next.ServeHTTP(w, r)
		
		// Log the request
		duration := time.Since(start)
		log.Printf("%s %s - %v", r.Method, r.URL.Path, duration)
	}
}

func main() {
	// Set up routes with middleware
	http.HandleFunc("/", loggingMiddleware(homeHandler))
	http.HandleFunc("/users", loggingMiddleware(usersHandler))
	http.HandleFunc("/health", loggingMiddleware(healthHandler))
	http.HandleFunc("/about", loggingMiddleware(aboutHandler))

	port := ":8080"
	
	fmt.Printf("🚀 Starting Go Web Server on port %s\n", port)
	fmt.Println("📍 Available endpoints:")
	fmt.Println("   GET  http://localhost:8080/       - Welcome message")
	fmt.Println("   GET  http://localhost:8080/users  - Get all users")
	fmt.Println("   POST http://localhost:8080/users  - Create user")
	fmt.Println("   GET  http://localhost:8080/health - Health check")
	fmt.Println("   GET  http://localhost:8080/about  - API info")
	fmt.Println("\n💡 Example POST request:")
	fmt.Println(`   curl -X POST http://localhost:8080/users \
     -H "Content-Type: application/json" \
     -d '{"name":"Alice","email":"alice@example.com"}'`)
	fmt.Println("\n🛑 Press Ctrl+C to stop the server")

	// Start the server
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
