package models

type Person struct {
	Name string `json:"name"`
	Pass string `json:"pass"`
}

type User struct {
	Name     string `json:"name" validate:"required,min=3,max=32"`
	IsActive *bool  `json:"is_active" validate:"required"`
	Email    string `json:"email,omitempty" validate:"required,email,min=3,max=32"`
}