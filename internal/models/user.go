package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID  `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey;column:id"`
	GoogleID  *string    `json:"google_id" gorm:"column:google_id;null"`
	Password  *string    `json:"-" gorm:"column:password;null;size:256"`
	Name      string     `json:"name" gorm:"column:name;not null;size:150"`
	Surname   string     `json:"surname" gorm:"column:surname;not null;size:150"`
	Age       *int       `json:"age" gorm:"column:age;null"`
	Birthdate *time.Time `json:"birthdate" gorm:"column:birthdate"`
	Email     string     `json:"email" gorm:"column:email;not null;size:150"`
	CreatedAt time.Time  `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}
