package router

import (
	"net/http"

	"github.com/Samir-Minddeft/student-api/internal/http/handler/student"
	"github.com/Samir-Minddeft/student-api/internal/storage"
)

func Router(storage storage.Storage) *http.ServeMux {

	router := http.NewServeMux()
	router.HandleFunc("POST /api/student/create", student.CreateStudent(storage))
	router.HandleFunc("GET /api/student/{id}/get", student.GetStudentById(storage))
	router.HandleFunc("GET /api/student/list/get", student.GetStudentList(storage))
	router.HandleFunc("PATCH /api/student/{id}/update", student.UpdateStudent(storage))
	router.HandleFunc("DELETE /api/student/{id}/delete", student.DeleteStudent(storage))

	return router
}
