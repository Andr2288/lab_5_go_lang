package models

type Student struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Age     int    `json:"age"`
	GroupID int    `json:"group_id"`
}

type Teacher struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Subject string `json:"subject"`
}

type Group struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	TeacherID  int    `json:"teacher_id"`
	CourseYear int    `json:"course_year"`
}