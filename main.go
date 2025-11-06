package main

import (
	"fmt"
	"log"
	"net/http"
	"rest-api/controllers"
	"rest-api/repositories"
	"rest-api/services"
)

func main() {

	studentRepo := repositories.NewStudentRepository("data/students.json")
	teacherRepo := repositories.NewTeacherRepository("data/teachers.json")
	groupRepo := repositories.NewGroupRepository("data/groups.json")

	studentService := services.NewStudentService(studentRepo)
	teacherService := services.NewTeacherService(teacherRepo)
	groupService := services.NewGroupService(groupRepo)

	studentController := controllers.NewStudentController(studentService)
	teacherController := controllers.NewTeacherController(teacherService)
	groupController := controllers.NewGroupController(groupService)

	http.HandleFunc("/students", studentController.HandleStudents)
	http.HandleFunc("/students/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/students" || r.URL.Path == "/students/" {
			studentController.HandleStudents(w, r)
		} else {
			studentController.HandleStudent(w, r)
		}
	})

	http.HandleFunc("/teachers", teacherController.HandleTeachers)
	http.HandleFunc("/teachers/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/teachers" || r.URL.Path == "/teachers/" {
			teacherController.HandleTeachers(w, r)
		} else {
			teacherController.HandleTeacher(w, r)
		}
	})

	http.HandleFunc("/groups", groupController.HandleGroups)
	http.HandleFunc("/groups/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/groups" || r.URL.Path == "/groups/" {
			groupController.HandleGroups(w, r)
		} else {
			groupController.HandleGroup(w, r)
		}
	})

	fmt.Println("Server is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}