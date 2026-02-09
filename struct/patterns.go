package main

import (
	"fmt"
)

// ===== 1. BASIC STRUCT =====
type Address struct {
	Street string
	City   string
	Zip    string
}

// ===== 2. EMBEDDED STRUCT (Composition) =====
type Employee struct {
	ID      int
	Name    string
	Salary  float64
	Address Address // Embedded - composition
}

// ===== 3. EMBEDDED STRUCT WITH SAME TYPE NAME (Forwarding) =====
type Admin struct {
	Employee    // Embedded struct - fields are promoted
	Permissions string
}

// ===== 4. MULTIPLE EMBEDDING =====
type Manager struct {
	Employee
	Department string
	TeamSize   int
}

type Student struct {
	ID   int
	Name string
	Age  int
}

func (s Student) GetName() string {
	return s.Name
}

func (s Student) GetAge() int {
	return s.Age
}

// ===== 6. STRUCT WITH SLICE OF STRUCT =====
type Department struct {
	Name      string
	Employees []Employee
}

// ===== 8. NESTED STRUCT (Anonymous) =====
type User struct {
	ID       int
	UserInfo struct {
		FirstName string
		LastName  string
		Email     string
	}
	Settings struct {
		Notifications bool
		DarkMode      bool
	}
}

// ===== 9. STRUCT WITH POINTERS =====
type Project struct {
	Name    string
	Manager *Employee
	Members []*Employee
	Budget  *float64
}

// ===== 10. GENERIC-LIKE PATTERN (Using interface{}) =====
type GenericContainer struct {
	Data interface{}
	Type string
}

// ExampleStructPatterns demonstrates all struct patterns
func ExampleStructPatterns() {
	fmt.Println("===== STRUCT PATTERNS =====\n")

	// 1. Basic Struct
	fmt.Println("1. Basic Struct:")
	addr := Address{Street: "123 Main St", City: "New York", Zip: "10001"}
	fmt.Printf("%+v\n\n", addr)

	// 2. Embedded Struct
	fmt.Println("2. Embedded Struct (Composition):")
	emp := Employee{
		ID:     101,
		Name:   "John Doe",
		Salary: 75000,
		Address: Address{
			Street: "456 Oak Ave",
			City:   "Boston",
			Zip:    "02101",
		},
	}
	fmt.Printf("%+v\n", emp)
	fmt.Printf("City: %s\n\n", emp.Address.City)

	// 3. Embedded Struct with Promotion
	fmt.Println("3. Embedded Struct with Field Promotion:")
	admin := Admin{
		Employee: Employee{
			ID:     102,
			Name:   "Jane Smith",
			Salary: 95000,
			Address: Address{
				Street: "789 Pine Rd",
				City:   "Boston",
				Zip:    "02102",
			},
		},
		Permissions: "all",
	}
	fmt.Printf("%+v\n", admin)
	// Access promoted field directly
	fmt.Printf("Name: %s (promoted from Employee)\n\n", admin.Name)

	// 4. Multiple Embedding
	fmt.Println("4. Multiple Embedding:")
	manager := Manager{
		Employee: Employee{
			ID:     103,
			Name:   "Bob Johnson",
			Salary: 120000,
			Address: Address{
				Street: "321 Elm St",
				City:   "Boston",
				Zip:    "02103",
			},
		},
		Department: "Engineering",
		TeamSize:   5,
	}
	fmt.Printf("%+v\n\n", manager)

}
