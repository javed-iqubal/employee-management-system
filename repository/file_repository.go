package repository

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/employee/model"
)

type FileRepository struct {
	filePath string
}

// Factory function
func NewFileRepository(filePath string) *FileRepository {

	return &FileRepository{
		filePath: filePath,
	}
}

// load json file
func (f *FileRepository) load() ([]model.Employee, error) {
	file, err := os.ReadFile(f.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Employee{}, nil
		}
	}
	// slice
	var employees []model.Employee
	if len(file) == 0 {
		return []model.Employee{}, nil
	}
	err = json.Unmarshal(file, &employees)
	return employees, err
}

// save data into json file
func (f *FileRepository) save(data []model.Employee) error {
	bytes, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return err
	}
	// return os.WriteFile(f.filePath, bytes, os.ModePerm)
	return os.WriteFile(f.filePath, bytes, 0644)
}

// Create

func (f *FileRepository) Create(employee model.Employee) error {
	employees, _ := f.load()
	for _, emp := range employees {
		if emp.ID == employee.ID {
			return fmt.Errorf("employee with id %d already exists", emp.ID)
		}
	}
	employees = append(employees, employee)
	return f.save(employees)
}

// getAll
func (f *FileRepository) GetAll() ([]model.Employee, error) {
	return f.load()
}

// getbyId
func (f *FileRepository) GetById(id int) (*model.Employee, error) {
	employees, _ := f.load()
	for _, emp := range employees {
		if emp.ID == id {
			return &emp, nil
		}
	}
	return nil, fmt.Errorf("employee with id %d doesnot exist", id)
}

// update
func (f *FileRepository) Update(employee model.Employee) error {
	employees, _ := f.load()
	for index, emp := range employees {
		if emp.ID == employee.ID {
			employees[index] = employee
			return f.save(employees)
		}
	}
	return fmt.Errorf("employee with id %d does not exist", employee.ID)
}

// Delete
func (f *FileRepository) Delete(id int) error {

	employees, _ := f.load()
	for index, emp := range employees {
		if emp.ID == id {
			employees = append(employees[:index], employees[index+1:]...)
			return f.save(employees)
		}
	}
	return fmt.Errorf("employee with id %d does not exit", id)
}
