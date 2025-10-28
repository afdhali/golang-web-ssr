package entity

import "time"

// User adalah model/entity yang merepresentasikan table users di database
// Struct ini digunakan untuk mapping data dari database ke Go object
type User struct {
	ID        int       `db:"id"`         // Primary key
	Name      string    `db:"name"`       // Nama user
	Email     string    `db:"email"`      // Email user (unique)
	CreatedAt time.Time `db:"created_at"` // Waktu dibuat
	UpdatedAt time.Time `db:"updated_at"` // Waktu diupdate
}

// NewUser adalah constructor untuk membuat instance User baru
// Best practice: Gunakan constructor untuk inisialisasi object
func NewUser(name, email string) *User {
	return &User{
		Name:  name,
		Email: email,
	}
}