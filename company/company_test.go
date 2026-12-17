package company

import "testing"

func TestNewCompany(t *testing.T) {
	c := NewCompany()

	if c == nil {
		t.Fatal("NewCompany returned nil")
	}

	if len(c.Employees) != 0 {
		t.Errorf("Expected empty employees map")
	}
}

func TestAddFullTimeEmployee(t *testing.T) {
	c := NewCompany()

	err := c.AddEmployee(1, FullTimeEmployee{
		ID:            1,
		Name:          "Ali",
		MonthlySalary: 300000,
	})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(c.Employees) != 1 {
		t.Errorf("Expected 1 employee, got %d", len(c.Employees))
	}
}

func TestAddPartTimeEmployee(t *testing.T) {
	c := NewCompany()

	err := c.AddEmployee(2, PartTimeEmployee{
		ID:          2,
		Name:        "Ayan",
		HourlyRate:  2000,
		HoursWorked: 80,
	})

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	employee := c.Employees[2]

	if employee.GetDetails() == "" {
		t.Error("Employee details should not be empty")
	}
}

func TestAddDuplicateEmployee(t *testing.T) {
	c := NewCompany()

	c.AddEmployee(1, FullTimeEmployee{
		ID:   1,
		Name: "Ali",
	})

	err := c.AddEmployee(1, FullTimeEmployee{
		ID:   1,
		Name: "Ayan",
	})

	if err == nil {
		t.Error("Expected error for duplicate employee ID")
	}
}

func TestEmployeeInterface(t *testing.T) {
	var employee Employee = FullTimeEmployee{
		ID:            1,
		Name:          "Ali",
		MonthlySalary: 300000,
	}

	if employee.GetDetails() == "" {
		t.Error("GetDetails returned empty string")
	}
}
