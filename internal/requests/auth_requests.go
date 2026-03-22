package requests

import "time"

type RegisterRequest struct {
	Email     string     `json:"email" binding:"required,email"`
	Password  string     `json:"password" binding:"required,min=8"`
	Name      string     `json:"name" binding:"required"`
	Surname   string     `json:"surname" binding:"required"`
	Age       *int       `json:"age"`
	Birthdate *time.Time `json:"birthdate"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}
