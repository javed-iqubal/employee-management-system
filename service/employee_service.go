package service

import (
	"github.com/employee/model"
	"github.com/employee/repository"
)

type EmployeeService struct {
	// Dependency injection - Composition/Embbeding
	repo repository.EmployeeRepository
}

func NewEmplyeeService(repository repository.EmployeeRepository) *EmployeeService {
	return &EmployeeService{repo: repository}
}

// APIs
func (s *EmployeeService) Create(employee model.Employee) error {
	return s.repo.Create(employee)
}
func (s *EmployeeService) FindAll() ([]model.Employee, error) {
	return s.repo.GetAll()
}

func (s *EmployeeService) GetById(id int) (*model.Employee, error) {
	return s.repo.GetById(id)
}

func (s *EmployeeService) Update(employee model.Employee) error {
	return s.repo.Update(employee)
}
func (s *EmployeeService) Delete(id int) error {
	return s.repo.Delete(id)
}
