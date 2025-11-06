package repositories

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"os"
	"rest-api/models"
)

type GroupRepository struct {
	filePath string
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