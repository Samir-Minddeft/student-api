package types

type Student struct {
	Id    int    `json:"id"`
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required"`
	Age   int    `json:"age" validate:"required"`
}

type UpdateStudentRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
	Age   *int64  `json:"age"`
}
