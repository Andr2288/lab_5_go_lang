package repositories

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"rest-api/models"
	"strconv"
	"strings"
)

type StudentRepository struct {
	filePath string
}

type StudentFilter struct {
	Name    string
	Age     int
	GroupID int
}

func NewStudentRepository(filePath string) *StudentRepository {
	return &StudentRepository{filePath: filePath}
}

// GetAll з можливістю фільтрації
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

// GetAllWithFilter отримує всіх студентів з фільтрацією
func (r *StudentRepository) GetAllWithFilter(filter StudentFilter) ([]models.Student, error) {
	students, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	var filtered []models.Student
	for _, student := range students {
		if r.matchesFilter(student, filter) {
			filtered = append(filtered, student)
		}
	}

	return filtered, nil
}

// matchesFilter перевіряє чи підходить студент під фільтр
func (r *StudentRepository) matchesFilter(student models.Student, filter StudentFilter) bool {
	if filter.Name != "" && !strings.Contains(strings.ToLower(student.Name), strings.ToLower(filter.Name)) {
		return false
	}
	if filter.Age > 0 && student.Age != filter.Age {
		return false
	}
	if filter.GroupID > 0 && student.GroupID != filter.GroupID {
		return false
	}
	return true
}

// ParseStudentFilter парсить query parameters у фільтр
func ParseStudentFilter(queryParams map[string][]string) StudentFilter {
	filter := StudentFilter{}

	if name := queryParams["name"]; len(name) > 0 {
		filter.Name = name[0]
	}

	if age := queryParams["age"]; len(age) > 0 {
		if ageInt, err := strconv.Atoi(age[0]); err == nil {
			filter.Age = ageInt
		}
	}

	if groupID := queryParams["group_id"]; len(groupID) > 0 {
		if groupIDInt, err := strconv.Atoi(groupID[0]); err == nil {
			filter.GroupID = groupIDInt
		}
	}

	return filter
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