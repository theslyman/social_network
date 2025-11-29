package models

import "time"

type User struct {
	ID             int64     `db:"id"`
	Email          string    `db:"email"`
	PasswordHash   string    `db:"password_hash"`
	FirstName      string    `db:"first_name"`
	LastName       string    `db:"last_name"`
	Nickname       *string   `db:"nickname"` //optional fields
	About          *string   `db:"about"`//optional fields
	AvatarURL      *string   `db:"avatar_url"` //optional fields
	DateOfBirth    string    `db:"date_of_birth"`
	ProfilePrivacy string    `db:"profile_privacy"`
	CreatedAt      time.Time `db:"created_at"` //use time.Time for timestamps so go hnadles formatting
	UpdatedAt      time.Time `db:"updated_at"`
}
