package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Samir-Minddeft/student-api/internal/storage"
	"github.com/Samir-Minddeft/student-api/internal/types"
	"github.com/Samir-Minddeft/student-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func CreateStudent(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
		}

		// Request validation
		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadGateway, response.ValidationError(validateErrs))
			return
		}

		lastId, err := storage.CreateStudent(student.Email, student.Name, student.Age)

		if err != nil {
			slog.Error(err.Error())
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})
	}
}

func GetStudentById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("getting a student", slog.String("ID", id))
		intId, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		student, err := storage.GetStudentById(intId)

		if err != nil {
			slog.Error("error getting user", slog.String("id", id))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}
		response.WriteJson(w, http.StatusOK, student)
	}
}

func GetStudentList(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		students, err := storage.GetStudentList()
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
		}

		response.WriteJson(w, http.StatusOK, students)
	}
}

func UpdateStudent(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var student types.UpdateStudentRequest

		err := json.NewDecoder(r.Body).Decode(&student)

		// Manual validation for partial updates
		var validationErrors []string
		if student.Name != nil && *student.Name == "" {
			validationErrors = append(validationErrors, "invalid name")
		}

		if student.Email != nil && *student.Email == "" {
			validationErrors = append(validationErrors, "invalid email")
		}

		if student.Age != nil && *student.Age <= 0 {
			validationErrors = append(validationErrors, "invalid age")
		}

		if len(validationErrors) > 0 {
			response.WriteJson(w, http.StatusBadRequest, response.ValidationErrors(validationErrors))
			return
		}

		intId, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// Prepare values for storage
		var name string
		if student.Name != nil {
			name = *student.Name
		}

		var email string
		if student.Email != nil {
			email = *student.Email
		}

		var age int
		if student.Age != nil {
			age = int(*student.Age)
		}

		updatedStudent, err := storage.UpdateStudent(intId, name, email, age)
		if err != nil {
			slog.Error("failed to update student", slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, updatedStudent)
	}
}

func DeleteStudent(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		intId, err := strconv.ParseInt(id, 10, 64)

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		res, err := storage.DeleteStudent(intId)

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
		}

		response.WriteJson(w, http.StatusOK, map[string]string{"msg": res})

	}
}
