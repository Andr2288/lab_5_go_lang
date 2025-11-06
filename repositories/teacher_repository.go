package repositories

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"rest-api/models"
	"strings"
)

type TeacherRepository struct {
	filePath string
}

type TeacherFilter struct {
	Name    string
	Subject string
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

// GetAllWithFilter отримує всіх вчителів з фільтрацією
func (r *TeacherRepository) GetAllWithFilter(filter TeacherFilter) ([]models.Teacher, error) {
	teachers, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	var filtered []models.Teacher
	for _, teacher := range teachers {
		if r.matchesFilter(teacher, filter) {
			filtered = append(filtered, teacher)
		}
	}

	return filtered, nil
}

// matchesFilter перевіряє чи підходить вчитель під фільтр
func (r *TeacherRepository) matchesFilter(teacher models.Teacher, filter TeacherFilter) bool {
	if filter.Name != "" && !strings.Contains(strings.ToLower(teacher.Name), strings.ToLower(filter.Name)) {
		return false
	}
	if filter.Subject != "" && !strings.Contains(strings.ToLower(teacher.Subject), strings.ToLower(filter.Subject)) {
		return false
	}
	return true
}

// ParseTeacherFilter парсить query parameters у фільтр
func ParseTeacherFilter(queryParams map[string][]string) TeacherFilter {
	filter := TeacherFilter{}

	if name := queryParams["name"]; len(name) > 0 {
		filter.Name = name[0]
	}

	if subject := queryParams["subject"]; len(subject) > 0 {
		filter.Subject = subject[0]
	}

	return filter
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