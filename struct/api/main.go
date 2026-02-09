package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"struct-api/models"
	"time"
)

// In-memory storage (for demo purposes)
var (
	users         []models.User
	products      []models.Product
	nextUserID    int = 1
	nextProductID int = 1
)

// ===== USER HANDLERS =====

// POST /users - Create a new user
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	// Set response header
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  405,
			Message: "Method not allowed",
			Error:   "Only POST requests are allowed",
		})
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  400,
			Message: "Bad request",
			Error:   "Failed to read request body",
		})
		return
	}
	defer r.Body.Close()

	// Unmarshal JSON into CreateUserRequest struct
	var createReq models.CreateUserRequest
	err = json.Unmarshal(body, &createReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  400,
			Message: "Bad request",
			Error:   fmt.Sprintf("Invalid JSON: %v", err),
		})
		return
	}

	// Validate input
	if createReq.Name == "" || createReq.Email == "" || createReq.Age <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  400,
			Message: "Validation failed",
			Error:   "Name, email, and age are required",
		})
		return
	}

	// Create new user
	newUser := models.User{
		ID:        nextUserID,
		Name:      createReq.Name,
		Email:     createReq.Email,
		Age:       createReq.Age,
		CreatedAt: time.Now(),
	}
	nextUserID++

	// Store user
	users = append(users, newUser)

	// Create response
	userResp := models.UserResponse{
		ID:        newUser.ID,
		Name:      newUser.Name,
		Email:     newUser.Email,
		Age:       newUser.Age,
		CreatedAt: newUser.CreatedAt,
	}

	// Marshal and write response
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.APIResponse{
		Status:  201,
		Message: "User created successfully",
		Data:    userResp,
	})
}

// GET /users/:id - Get user by ID
func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  405,
			Message: "Method not allowed",
		})
		return
	}

	// Get ID from URL
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  400,
			Message: "Invalid ID",
			Error:   "ID must be a number",
		})
		return
	}

	// Find user
	for _, user := range users {
		if user.ID == id {
			userResp := models.UserResponse{
				ID:        user.ID,
				Name:      user.Name,
				Email:     user.Email,
				Age:       user.Age,
				CreatedAt: user.CreatedAt,
			}
			json.NewEncoder(w).Encode(models.APIResponse{
				Status:  200,
				Message: "User found",
				Data:    userResp,
			})
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(models.APIResponse{
		Status:  404,
		Message: "Not found",
		Error:   "User not found",
	})
}

// GET /users - Get all users
func GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  405,
			Message: "Method not allowed",
		})
		return
	}

	var userResps []models.UserResponse
	for _, user := range users {
		userResps = append(userResps, models.UserResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Age:       user.Age,
			CreatedAt: user.CreatedAt,
		})
	}

	json.NewEncoder(w).Encode(models.APIResponse{
		Status:  200,
		Message: fmt.Sprintf("Retrieved %d users", len(userResps)),
		Data:    userResps,
	})
}

// ===== PRODUCT HANDLERS =====

// POST /products - Create a new product
func CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  405,
			Message: "Method not allowed",
		})
		return
	}

	// Read and unmarshal request body
	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	var createReq models.CreateProductRequest
	err := json.Unmarshal(body, &createReq)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  400,
			Message: "Invalid JSON",
			Error:   err.Error(),
		})
		return
	}

	// Validate
	if createReq.Name == "" || createReq.Price <= 0 || createReq.Category == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  400,
			Message: "Validation failed",
			Error:   "Name, price, and category are required",
		})
		return
	}

	// Create product
	newProduct := models.Product{
		ID:       nextProductID,
		Name:     createReq.Name,
		Price:    createReq.Price,
		Category: createReq.Category,
		InStock:  createReq.InStock,
	}
	nextProductID++

	// Store product
	products = append(products, newProduct)

	// Marshal and respond
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.APIResponse{
		Status:  201,
		Message: "Product created successfully",
		Data:    newProduct,
	})
}

// GET /products - Get all products
func GetProductsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(models.APIResponse{
			Status:  405,
			Message: "Method not allowed",
		})
		return
	}

	json.NewEncoder(w).Encode(models.APIResponse{
		Status:  200,
		Message: fmt.Sprintf("Retrieved %d products", len(products)),
		Data:    products,
	})
}

// Health check
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"message": "API is running",
	})
}

func main() {
	fmt.Println("Starting Simple Struct API Server...")
	fmt.Println("Server running on http://localhost:8080")
	fmt.Println()
	fmt.Println("Available Endpoints:")
	fmt.Println("POST   /users        - Create new user (with JSON body)")
	fmt.Println("GET    /users        - Get all users")
	fmt.Println("GET    /users?id=1   - Get specific user by ID")
	fmt.Println("POST   /products     - Create new product (with JSON body)")
	fmt.Println("GET    /products     - Get all products")
	fmt.Println("GET    /health       - Health check")
	fmt.Println()

	// Register routes
	http.HandleFunc("/health", HealthHandler)

	// User routes
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			GetUserHandler(w, r)
		} else if r.Method == http.MethodPost {
			CreateUserHandler(w, r)
		} else if r.Method == http.MethodGet {
			GetUsersHandler(w, r)
		} else {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(models.APIResponse{
				Status:  405,
				Message: "Method not allowed",
			})
		}
	})

	// Product routes
	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			CreateProductHandler(w, r)
		} else if r.Method == http.MethodGet {
			GetProductsHandler(w, r)
		} else {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(models.APIResponse{
				Status:  405,
				Message: "Method not allowed",
			})
		}
	})

	// Start server
	log.Fatal(http.ListenAndServe(":8080", nil))
}
