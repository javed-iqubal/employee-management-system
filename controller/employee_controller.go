package controller

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/employee/model"
	"github.com/employee/service"
)

type CLIHandler struct {
	service *service.EmployeeService
	reader  *bufio.Reader
}

// Create controller instance
func NewCLIHandler(s *service.EmployeeService) *CLIHandler {
	return &CLIHandler{
		service: s,
		reader:  bufio.NewReader(os.Stdin), // bind the keyboard with buffer
	}
}

// methods of controller

func (h *CLIHandler) ReadInput(prompt string) string {
	fmt.Print(prompt)
	input, _ := h.reader.ReadString('\n')
	return strings.TrimSpace(input)
}

// read int

func (h *CLIHandler) ReadInt(prompt string) int {
	//fmt.Print(prompt)
	for {
		value := h.ReadInput(prompt)
		num, err := strconv.Atoi(value)
		if err != nil {
			fmt.Println("Invalid number")
			continue
		}
		return num
	}
}

func (h *CLIHandler) Create() {
	id := h.ReadInt("Enter employee id: ")
	name := h.ReadInput("Enter employee name: ")
	age := h.ReadInt("Enter employee Age: ")

	err := h.service.Create(model.Employee{
		ID:   id,
		Name: name,
		Age:  age,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Employee created successfully")
}

func (h *CLIHandler) list() {
	data, _ := h.service.FindAll()
	for _, emp := range data {
		fmt.Printf("ID: %d Name: %s Age: %d \n", emp.ID, emp.Name, emp.Age)
	}
}

func (h *CLIHandler) get() {
	id := h.ReadInt("Enter employee id: ")
	emp, err := h.service.GetById(id)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("ID: %d Name: %s Age: %d \n", emp.ID, emp.Name, emp.Age)
}

func (h *CLIHandler) update() {
	id := h.ReadInt("Enter employee id: ")
	name := h.ReadInput("Enter employee name: ")
	age := h.ReadInt("Enter employee age: ")

	err := h.service.Update(model.Employee{ID: id, Name: name, Age: age})

	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Employee with id %d updated successfully.", id)

}

func (h *CLIHandler) delete() {
	id := h.ReadInt("Enter employee id: ")
	err := h.service.Delete(id)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Employee with id %d deleted successfully.", id)
}

func (h *CLIHandler) Start() {
	for {
		fmt.Printf("\n1. Add \n2. List \n3. Get \n4. Update \n5. Delete \n6. Exit \n")

		choice := h.ReadInt("Enter your choice: ")

		switch choice {
		case 1:
			h.Create()
		case 2:
			h.list()
		case 3:
			h.get()
		case 4:
			h.update()
		case 5:
			h.delete()
		case 6:
			fmt.Println("Thank you!")
			os.Exit(0)
		}
	}
}
