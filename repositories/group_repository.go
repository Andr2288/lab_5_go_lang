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

type GroupRepository struct {
	filePath string
}

type GroupFilter struct {
	Name       string
	TeacherID  int
	CourseYear int
}

func NewGroupRepository(filePath string) *GroupRepository {
	return &GroupRepository{filePath: filePath}
}

// GetAll
func (r *GroupRepository) GetAll() ([]models.Group, error) {
	var groups []models.Group

	file, err := os.Open(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return groups, nil
		}
		return nil, err
	}
	defer file.Close()

	data, err := ioutil.ReadAll(file)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return groups, nil
	}

	err = json.Unmarshal(data, &groups)
	if err != nil {
		return nil, err
	}

	return groups, nil
}

// GetAllWithFilter отримує всі групи з фільтрацією
func (r *GroupRepository) GetAllWithFilter(filter GroupFilter) ([]models.Group, error) {
	groups, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	var filtered []models.Group
	for _, group := range groups {
		if r.matchesFilter(group, filter) {
			filtered = append(filtered, group)
		}
	}

	return filtered, nil
}

// matchesFilter перевіряє чи підходить група під фільтр
func (r *GroupRepository) matchesFilter(group models.Group, filter GroupFilter) bool {
	if filter.Name != "" && !strings.Contains(strings.ToLower(group.Name), strings.ToLower(filter.Name)) {
		return false
	}
	if filter.TeacherID > 0 && group.TeacherID != filter.TeacherID {
		return false
	}
	if filter.CourseYear > 0 && group.CourseYear != filter.CourseYear {
		return false
	}
	return true
}

// ParseGroupFilter парсить query parameters у фільтр
func ParseGroupFilter(queryParams map[string][]string) GroupFilter {
	filter := GroupFilter{}

	if name := queryParams["name"]; len(name) > 0 {
		filter.Name = name[0]
	}

	if teacherID := queryParams["teacher_id"]; len(teacherID) > 0 {
		if teacherIDInt, err := strconv.Atoi(teacherID[0]); err == nil {
			filter.TeacherID = teacherIDInt
		}
	}

	if courseYear := queryParams["course_year"]; len(courseYear) > 0 {
		if courseYearInt, err := strconv.Atoi(courseYear[0]); err == nil {
			filter.CourseYear = courseYearInt
		}
	}

	return filter
}

// GetByID
func (r *GroupRepository) GetByID(id int) (*models.Group, error) {
	groups, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for _, group := range groups {
		if group.ID == id {
			return &group, nil
		}
	}

	return nil, errors.New("group not found")
}

// Create
func (r *GroupRepository) Create(group models.Group) (*models.Group, error) {
	groups, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	// Генеруємо новий ID
	maxID := 0
	for _, g := range groups {
		if g.ID > maxID {
			maxID = g.ID
		}
	}
	group.ID = maxID + 1

	groups = append(groups, group)

	err = r.saveAll(groups)
	if err != nil {
		return nil, err
	}

	return &group, nil
}

// Update
func (r *GroupRepository) Update(id int, updatedGroup models.Group) (*models.Group, error) {
	groups, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	found := false
	for i, group := range groups {
		if group.ID == id {
			updatedGroup.ID = id
			groups[i] = updatedGroup
			found = true
			break
		}
	}

	if !found {
		return nil, errors.New("group not found")
	}

	err = r.saveAll(groups)
	if err != nil {
		return nil, err
	}

	return &updatedGroup, nil
}

// Delete
func (r *GroupRepository) Delete(id int) error {
	groups, err := r.GetAll()
	if err != nil {
		return err
	}

	found := false
	newGroups := []models.Group{}
	for _, group := range groups {
		if group.ID != id {
			newGroups = append(newGroups, group)
		} else {
			found = true
		}
	}

	if !found {
		return errors.New("group not found")
	}

	return r.saveAll(newGroups)
}

// saveAll
func (r *GroupRepository) saveAll(groups []models.Group) error {
	data, err := json.MarshalIndent(groups, "", "  ")
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(r.filePath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}