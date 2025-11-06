package repositories

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"rest-api/models"
)

type StudentRepository struct {
	filePath string
}

func NewStudentRepository(filePath string) *StudentRepository {
	return &StudentRepository{filePath: filePath}
}

// GetAll
func (r *StudentRepository) GetAll() ([]models.Student, error) {
	var students []models.Student

	file, err := os.Open(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return students, nil
		}
		return nil, err
	}
	defer file.Close()

	data, err := ioutil.ReadAll(file)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return students, nil
	}

	err = json.Unmarshal(data, &students)
	if err != nil {
		return nil, err
	}

	return students, nil
}

// GetByID
func (r *StudentRepository) GetByID(id int) (*models.Student, error) {
	students, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for _, student := range students {
		if student.ID == id {
			return &student, nil
		}
	}

	return nil, errors.New("student not found")
}

// Create
func (r *StudentRepository) Create(student models.Student) (*models.Student, error) {
	students, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	maxID := 0
	for _, s := range students {
		if s.ID > maxID {
			maxID = s.ID
		}
	}
	student.ID = maxID + 1

	students = append(students, student)

	err = r.saveAll(students)
	if err != nil {
		return nil, err
	}

	return &student, nil
}

// Update
func (r *StudentRepository) Update(id int, updatedStudent models.Student) (*models.Student, error) {
	students, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	found := false
	for i, student := range students {
		if student.ID == id {
			updatedStudent.ID = id
			students[i] = updatedStudent
			found = true
			break
		}
	}

	if !found {
		return nil, errors.New("student not found")
	}

	err = r.saveAll(students)
	if err != nil {
		return nil, err
	}

	return &updatedStudent, nil
}

// Delete
func (r *StudentRepository) Delete(id int) error {
	students, err := r.GetAll()
	if err != nil {
		return err
	}

	found := false
	newStudents := []models.Student{}
	for _, student := range students {
		if student.ID != id {
			newStudents = append(newStudents, student)
		} else {
			found = true
		}
	}

	if !found {
		return errors.New("student not found")
	}

	return r.saveAll(newStudents)
}

// saveAll
func (r *StudentRepository) saveAll(students []models.Student) error {
	data, err := json.MarshalIndent(students, "", "  ")
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(r.filePath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}