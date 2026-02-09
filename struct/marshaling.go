package main

import (
	"encoding/json"
	"fmt"
	"log"
)

// ===== STRUCTS FOR MARSHALING/UNMARSHALING EXAMPLES =====

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Order struct {
	OrderID  string    `json:"order_id"`
	Customer string    `json:"customer_name"`
	Products []Product `json:"products"`
	Total    float64   `json:"total"`
}

type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// Methods for calculation
func (o *Order) CalculateTotal() {
	o.Total = 0
	for _, p := range o.Products {
		o.Total += p.Price
	}
}

// ===== MARSHALING EXAMPLES =====
func ExampleMarshaling() {
	fmt.Println("===== MARSHALING EXAMPLES =====\n")

	// Example 1: Basic Marshal
	fmt.Println("1. Basic Marshal:")
	product := Product{ID: 1, Name: "Laptop", Price: 999.99}
	jsonBytes, err := json.Marshal(product)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(jsonBytes))
	fmt.Println()

	// Example 2: Pretty Print Marshal
	fmt.Println("2. Pretty Print (MarshalIndent):")
	prettyJSON, _ := json.MarshalIndent(product, "", "  ")
	fmt.Println(string(prettyJSON))
	fmt.Println()

	// Example 3: Marshal Slice of Structs
	fmt.Println("3. Marshal Slice of Structs:")
	products := []Product{
		{ID: 1, Name: "Laptop", Price: 999.99},
		{ID: 2, Name: "Mouse", Price: 29.99},
		{ID: 3, Name: "Keyboard", Price: 79.99},
	}
	sliceJSON, _ := json.MarshalIndent(products, "", "  ")
	fmt.Println(string(sliceJSON))
	fmt.Println()

	// Example 4: Marshal Nested Structs
	fmt.Println("4. Marshal Nested Structs:")
	order := Order{
		OrderID:  "ORD-001",
		Customer: "John Doe",
		Products: products,
		Total:    0,
	}
	order.CalculateTotal()
	orderJSON, _ := json.MarshalIndent(order, "", "  ")
	fmt.Println(string(orderJSON))
	fmt.Println()

	// Example 5: Marshal to Custom JSON Response
	fmt.Println("5. Marshal Custom Response:")
	response := APIResponse{
		Status:  "success",
		Message: "Order created successfully",
		Data:    order,
	}
	respJSON, _ := json.MarshalIndent(response, "", "  ")
	fmt.Println(string(respJSON))
	fmt.Println()
}

// ===== UNMARSHALING EXAMPLES =====
func ExampleUnmarshaling() {
	fmt.Println("===== UNMARSHALING EXAMPLES =====\n")

	// Example 1: Basic Unmarshal
	fmt.Println("1. Basic Unmarshal:")
	jsonStr := `{"id":10,"name":"Monitor","price":299.99}`
	var product Product
	err := json.Unmarshal([]byte(jsonStr), &product)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", product)
	fmt.Println()

	// Example 2: Unmarshal Slice
	fmt.Println("2. Unmarshal Slice of Structs:")
	jsonArray := `[
		{"id":1,"name":"Laptop","price":999.99},
		{"id":2,"name":"Mouse","price":29.99},
		{"id":3,"name":"Monitor","price":299.99}
	]`
	var productList []Product
	json.Unmarshal([]byte(jsonArray), &productList)
	for i, p := range productList {
		fmt.Printf("  Product %d: %+v\n", i+1, p)
	}
	fmt.Println()

	// Example 3: Unmarshal Nested Structs
	fmt.Println("3. Unmarshal Nested Structs:")
	orderJSON := `{
		"order_id":"ORD-002",
		"customer_name":"Jane Smith",
		"products":[
			{"id":1,"name":"Laptop","price":999.99},
			{"id":2,"name":"Mouse","price":29.99}
		],
		"total":1029.98
	}`
	var order Order
	json.Unmarshal([]byte(orderJSON), &order)
	fmt.Printf("Order ID: %s\n", order.OrderID)
	fmt.Printf("Customer: %s\n", order.Customer)
	fmt.Printf("Products: %d\n", len(order.Products))
	for _, p := range order.Products {
		fmt.Printf("  - %s: $%.2f\n", p.Name, p.Price)
	}
	fmt.Printf("Total: $%.2f\n\n", order.Total)

	// Example 4: Unmarshal with Validation
	fmt.Println("4. Unmarshal with Error Handling:")
	invalidJSON := `{"id":"not-a-number","name":"Product"}`
	var invalidProduct Product
	err = json.Unmarshal([]byte(invalidJSON), &invalidProduct)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		fmt.Println("Failed to unmarshal - type mismatch")
	}
	fmt.Println()

	// Example 5: Unmarshal into Interface{}
	fmt.Println("5. Unmarshal into interface{}:")
	anyJSON := `{
		"status":"success",
		"message":"Data retrieved",
		"data":{"id":1,"name":"Product","price":99.99}
	}`
	var anyData map[string]interface{}
	json.Unmarshal([]byte(anyJSON), &anyData)
	fmt.Printf("Status: %v\n", anyData["status"])
	fmt.Printf("Message: %v\n", anyData["message"])
	fmt.Printf("Data: %+v\n\n", anyData["data"])

	// Example 6: Round-trip (Marshal then Unmarshal)
	fmt.Println("6. Round-trip Marshal/Unmarshal:")
	original := Product{ID: 5, Name: "Keyboard", Price: 149.99}
	fmt.Printf("Original: %+v\n", original)

	// Marshal to JSON
	jsonData, _ := json.Marshal(original)
	fmt.Printf("JSON: %s\n", string(jsonData))

	// Unmarshal back to struct
	var restored Product
	json.Unmarshal(jsonData, &restored)
	fmt.Printf("Restored: %+v\n", restored)
	fmt.Printf("Are they equal? %v\n\n", original == restored)
}



// ===== COMBINED EXAMPLE =====
func ExampleCombined() {
	fmt.Println("===== COMBINED EXAMPLE =====\n")

	// Create complex order
	products := []Product{
		{ID: 1, Name: "Monitor", Price: 399.99},
		{ID: 2, Name: "Keyboard", Price: 149.99},
		{ID: 3, Name: "Mouse", Price: 79.99},
	}

	order := Order{
		OrderID:  "ORD-2024-001",
		Customer: "Bob Wilson",
		Products: products,
	}
	order.CalculateTotal()

	// Marshal to JSON
	orderJSON, _ := json.MarshalIndent(order, "", "  ")
	fmt.Println("Original Order (Marshaled):")
	fmt.Println(string(orderJSON))
	fmt.Println()

	// Simulate sending over network and receiving
	receivedJSON := string(orderJSON)

	// Unmarshal received data
	var receivedOrder Order
	json.Unmarshal([]byte(receivedJSON), &receivedOrder)
	fmt.Println("Received and Unmarshaled Order:")
	fmt.Printf("Order ID: %s\n", receivedOrder.OrderID)
	fmt.Printf("Customer: %s\n", receivedOrder.Customer)
	fmt.Printf("Total: $%.2f\n", receivedOrder.Total)
	fmt.Println()
}
