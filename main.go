package main

import (
	"fmt"
	"log"
	"net/http"
	"rest-api/config"
	"rest-api/controllers"
	"rest-api/middleware"
	"rest-api/repositories"
	"rest-api/services"
)

func main() {

	dbConfig := config.NewConfig()
	defer dbConfig.Close()

	if err := dbConfig.CreateTables(); err != nil {
		log.Fatal("Помилка створення таблиць:", err)
	}

	if err := dbConfig.SeedData(); err != nil {
		log.Fatal("Помилка додавання початкових даних:", err)
	}

	studentRepo := repositories.NewStudentRepository(dbConfig.DB)
	teacherRepo := repositories.NewTeacherRepository(dbConfig.DB)
	groupRepo := repositories.NewGroupRepository(dbConfig.DB)

	studentService := services.NewStudentService(studentRepo)
	teacherService := services.NewTeacherService(teacherRepo)
	groupService := services.NewGroupService(groupRepo)

	studentController := controllers.NewStudentController(studentService)
	teacherController := controllers.NewTeacherController(teacherService)
	groupController := controllers.NewGroupController(groupService)

	middlewareChain := middleware.ChainMiddleware(
		middleware.LoggingMiddleware,
		middleware.AuthMiddleware,
	)

	http.Handle("/students", middlewareChain(http.HandlerFunc(studentController.HandleStudents)))
	http.Handle("/students/", middlewareChain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/students" || r.URL.Path == "/students/" {
			studentController.HandleStudents(w, r)
		} else {
			studentController.HandleStudent(w, r)
		}
	})))

	http.Handle("/teachers", middlewareChain(http.HandlerFunc(teacherController.HandleTeachers)))
	http.Handle("/teachers/", middlewareChain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/teachers" || r.URL.Path == "/teachers/" {
			teacherController.HandleTeachers(w, r)
		} else {
			teacherController.HandleTeacher(w, r)
		}
	})))

	http.Handle("/groups", middlewareChain(http.HandlerFunc(groupController.HandleGroups)))
	http.Handle("/groups/", middlewareChain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/groups" || r.URL.Path == "/groups/" {
			groupController.HandleGroups(w, r)
		} else {
			groupController.HandleGroup(w, r)
		}
	})))

	fmt.Println("Server is running on http://localhost:8080")
	fmt.Println("API Key for authorization: api-key-12345")
	fmt.Println("Add header: X-API-Key: api-key-12345")
	fmt.Println("Database: university_db (MySQL)")
	log.Fatal(http.ListenAndServe(":8080", nil))
}