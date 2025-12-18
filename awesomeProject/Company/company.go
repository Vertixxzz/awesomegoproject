package Company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID     uint64
	Name   string
	Salary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Full-time: %s (ID: %d), Salary: %.2f",
		e.Name, e.ID, e.Salary,
	)
}

type PartTimeEmployee struct {
	ID         uint64
	Name       string
	HourlyRate float64
	Hours      int
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Part-time: %s (ID: %d), Rate: %.2f, Hours: %d",
		e.Name, e.ID, e.HourlyRate, e.Hours,
	)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) {
	c.Employees[id] = e
}

func (c *Company) ListEmployees() {
	fmt.Println("Employees:")
	for _, e := range c.Employees {
		fmt.Println("-", e.GetDetails())
	}
}
