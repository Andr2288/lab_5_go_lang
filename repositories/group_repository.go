package repositories

import (
	"database/sql"
	"fmt"
	"net/url"
	"rest-api/models"
	"strconv"
)

type GroupRepository struct {
	db *sql.DB
}

type GroupFilter struct {
	Name       string
	TeacherID  int
	CourseYear int
}

func NewGroupRepository(db *sql.DB) *GroupRepository {
	return &GroupRepository{db: db}
}

func (r *GroupRepository) GetAll() ([]models.Group, error) {
	query := "SELECT id, name, teacher_id, course_year FROM groups"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.Group
	for rows.Next() {
		var group models.Group
		err := rows.Scan(&group.ID, &group.Name, &group.TeacherID, &group.CourseYear)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}

	return groups, nil
}

func (r *GroupRepository) GetAllWithFilter(filter GroupFilter) ([]models.Group, error) {
	query := "SELECT id, name, teacher_id, course_year FROM groups WHERE 1=1"
	args := []interface{}{}

	if filter.Name != "" {
		query += " AND name LIKE ?"
		args = append(args, "%"+filter.Name+"%")
	}

	if filter.TeacherID > 0 {
		query += " AND teacher_id = ?"
		args = append(args, filter.TeacherID)
	}

	if filter.CourseYear > 0 {
		query += " AND course_year = ?"
		args = append(args, filter.CourseYear)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []models.Group
	for rows.Next() {
		var group models.Group
		err := rows.Scan(&group.ID, &group.Name, &group.TeacherID, &group.CourseYear)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}

	return groups, nil
}

func ParseGroupFilter(queryParams url.Values) GroupFilter {
	filter := GroupFilter{}

	if name := queryParams.Get("name"); name != "" {
		filter.Name = name
	}

	if teacherID := queryParams.Get("teacher_id"); teacherID != "" {
		if teacherIDInt, err := strconv.Atoi(teacherID); err == nil {
			filter.TeacherID = teacherIDInt
		}
	}

	if courseYear := queryParams.Get("course_year"); courseYear != "" {
		if courseYearInt, err := strconv.Atoi(courseYear); err == nil {
			filter.CourseYear = courseYearInt
		}
	}

	return filter
}

func (r *GroupRepository) GetByID(id int) (*models.Group, error) {
	query := "SELECT id, name, teacher_id, course_year FROM groups WHERE id = ?"
	row := r.db.QueryRow(query, id)

	var group models.Group
	err := row.Scan(&group.ID, &group.Name, &group.TeacherID, &group.CourseYear)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("group not found")
		}
		return nil, err
	}

	return &group, nil
}

func (r *GroupRepository) Create(group models.Group) (*models.Group, error) {
	query := "INSERT INTO groups (name, teacher_id, course_year) VALUES (?, ?, ?)"
	result, err := r.db.Exec(query, group.Name, group.TeacherID, group.CourseYear)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	group.ID = int(id)
	return &group, nil
}

func (r *GroupRepository) Update(id int, updatedGroup models.Group) (*models.Group, error) {
	query := "UPDATE groups SET name = ?, teacher_id = ?, course_year = ? WHERE id = ?"
	result, err := r.db.Exec(query, updatedGroup.Name, updatedGroup.TeacherID, updatedGroup.CourseYear, id)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, fmt.Errorf("group not found")
	}

	updatedGroup.ID = id
	return &updatedGroup, nil
}

func (r *GroupRepository) Delete(id int) error {
	query := "DELETE FROM groups WHERE id = ?"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("group not found")
	}

	return nil
}