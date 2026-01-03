package main

import (
	"fmt"
	"sort"
	"strconv"
)

type Payer interface {
	getPaymentAmount() float64
}

type Person struct {
	ID      int
	Name    string
	Surname string
}

type Employee struct {
	Person
	Position string
	Salary   float64
}

func (e Employee) String() string {
	return "Employee: " + strconv.Itoa(e.ID) + ". " + e.Name + " " + e.Surname
}

func (e Employee) getPaymentAmount() float64 {
	return e.Salary
}

type Student struct {
	Person
	GPA float64
}

func (s Student) String() string {
	return "Student: " + strconv.Itoa(s.ID) + ". " + s.Name + " " + s.Surname
}

func (s Student) getPaymentAmount() float64 {
	if s.GPA > 2.67 {
		return 36660.00
	} else {
		return 0
	}
}

func main() {
	lst := []Payer{
		Employee{Person: Person{1, "John", "Lennon"}, Salary: 27045.78},
		Employee{Person: Person{2, "George", "Harrison"}, Salary: 50000.00},
		Student{Person: Person{3, "Ringo", "Starr"}, GPA: 2.32},
		Student{Person: Person{4, "Paul", "McCartney"}, GPA: 3.89},
	}

	sort.Slice(lst, func(i, j int) bool {
		return lst[i].getPaymentAmount() < lst[j].getPaymentAmount()
	})

	printData(lst)
}

func printData(lst []Payer) {
	for _, el := range lst {
		fmt.Println(el, "earns", el.getPaymentAmount())
	}
}
