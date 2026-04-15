package main

import (
	"github.com/employee/controller"
	"github.com/employee/repository"
	"github.com/employee/service"
)

func main() {

	repository := repository.NewFileRepository("storage/employees.json")
	service := service.NewEmplyeeService(repository)
	handler := controller.NewCLIHandler(service)
	handler.Start()

}
