package repositories

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"rest-api/models"
)

type TeacherRepository struct {
	filePath string
}

func NewTeacherRepository(filePath string) *TeacherRepository {
	return &TeacherRepository{filePath: filePath}
}

// GetAll
func (r *TeacherRepository) GetAll() ([]models.Teacher, error) {
	var teachers []models.Teacher

	file, err := os.Open(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return teachers, nil
		}
		return nil, err
	}
	defer file.Close()

	data, err := ioutil.ReadAll(file)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return teachers, nil
	}

	err = json.Unmarshal(data, &teachers)
	if err != nil {
		return nil, err
	}

	return teachers, nil
}

// GetByID
func (r *TeacherRepository) GetByID(id int) (*models.Teacher, error) {
	teachers, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for _, teacher := range teachers {
		if teacher.ID == id {
			return &teacher, nil
		}
	}

	return nil, errors.New("teacher not found")
}

// Create
func (r *TeacherRepository) Create(teacher models.Teacher) (*models.Teacher, error) {
	teachers, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	// Генеруємо новий ID
	maxID := 0
	for _, t := range teachers {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	teacher.ID = maxID + 1

	teachers = append(teachers, teacher)

	err = r.saveAll(teachers)
	if err != nil {
		return nil, err
	}

	return &teacher, nil
}

// Update
func (r *TeacherRepository) Update(id int, updatedTeacher models.Teacher) (*models.Teacher, error) {
	teachers, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	found := false
	for i, teacher := range teachers {
		if teacher.ID == id {
			updatedTeacher.ID = id
			teachers[i] = updatedTeacher
			found = true
			break
		}
	}

	if !found {
		return nil, errors.New("teacher not found")
	}

	err = r.saveAll(teachers)
	if err != nil {
		return nil, err
	}

	return &updatedTeacher, nil
}

// Delete
func (r *TeacherRepository) Delete(id int) error {
	teachers, err := r.GetAll()
	if err != nil {
		return err
	}

	found := false
	newTeachers := []models.Teacher{}
	for _, teacher := range teachers {
		if teacher.ID != id {
			newTeachers = append(newTeachers, teacher)
		} else {
			found = true
		}
	}

	if !found {
		return errors.New("teacher not found")
	}

	return r.saveAll(newTeachers)
}

// saveAll
func (r *TeacherRepository) saveAll(teachers []models.Teacher) error {
	data, err := json.MarshalIndent(teachers, "", "  ")
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(r.filePath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}