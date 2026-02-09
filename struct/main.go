package main

import (
	"fmt"
)

// Person struct with JSON tags
type Person struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// Greeting method
func (p Person) Greeting() string {
	return fmt.Sprintf("Hello, I'm %s and I'm %d years old", p.Name, p.Age)
}

// IsAdult method
func (p Person) IsAdult() bool {
	return p.Age >= 18
}

// UpdateEmail method (receiver is pointer)
func (p *Person) UpdateEmail(newEmail string) {
	p.Email = newEmail
}

// Company struct with JSON tags
type Company struct {
	Name      string   `json:"company_name"`
	Employees []Person `json:"employees"`
}

// AddEmployee method
func (c *Company) AddEmployee(p Person) {
	c.Employees = append(c.Employees, p)
}

// EmployeeCount method
func (c Company) EmployeeCount() int {
	return len(c.Employees)
}

func main() {

	s := Person{ID: 234, Name: "erteg"}

	fmt.Println(s)

}
