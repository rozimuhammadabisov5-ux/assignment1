package company

import (
	"fmt"
)

// Employee interface
type Employee interface {
	GetDetails() string
}

// Full-time employee
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Type: Full-time | Monthly Salary: %.2f",
		e.ID, e.Name, e.MonthlySalary,
	)
}

// Part-time employee
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Type: Part-time | Total Salary: %.2f",
		e.ID, e.Name, e.HourlyRate*e.HoursWorked,
	)
}

// Company
type Company struct {
	Employees map[uint64]Employee
}

// NewCompany creates a new company.
func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

// AddEmployee adds an employee.
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.Employees[id] = e
	return nil
}

// ListEmployees prints all employees.
func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No employees found.")
		return
	}

	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}

// RunCompany demonstrates the company system.
func RunCompany() {
	company := NewCompany()

	company.AddEmployee(1, FullTimeEmployee{
		ID:            1,
		Name:          "Ali",
		MonthlySalary: 300000,
	})

	company.AddEmployee(2, PartTimeEmployee{
		ID:          2,
		Name:        "Ayan",
		HourlyRate:  2000,
		HoursWorked: 80,
	})

	fmt.Println("\n=== Company Employees ===")
	company.ListEmployees()
}
