package repositories

import (
	"database/sql"

	"github.com/afdhali/golang-web-ssr/entity"
)

// UserRepository adalah interface yang mendefinisikan kontrak
// untuk operasi database pada entity User
// Keuntungan menggunakan interface:
// 1. Mudah untuk testing (bisa di-mock)
// 2. Loose coupling antara layer
// 3. Mudah untuk ganti implementasi
type UserRepository interface {
	FindAll() ([]entity.User, error)
	FindById(id int) (*entity.User, error)
	Create(user *entity.User) error
	Update(user *entity.User) error
	Delete(id int) error
}

// userRepositoryImpl adalah implementasi dari UserRepository interface
// Struct ini menyimpan database connection sebagai dependency
type userRepositoryImpl struct {
	db *sql.DB
}

// NewUserRepository adalah constructor untuk membuat instance UserRepository
// Parameter db di-inject dari luar (Dependency Injection)
func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

// FindAll mengambil semua data users dari database
// Return: slice of User dan error (jika ada)
func (r *userRepositoryImpl) FindAll() ([]entity.User, error) {
	// Query SQL untuk select semua users, diurutkan berdasarkan ID descending
	query := "SELECT id, name, email, created_at, updated_at FROM users ORDER BY id DESC"
	
	// Execute query, rows harus di-close setelah selesai
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Slice untuk menampung hasil query
	users := []entity.User{}
	
	// Loop semua rows dan scan ke struct User
	for rows.Next() {
		var user entity.User
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// FindById mengambil satu user berdasarkan ID
// Return: pointer User dan error (jika ada)
func (r *userRepositoryImpl) FindById(id int) (*entity.User, error) {
	// Query SQL dengan placeholder ? untuk parameter
	query := "SELECT id, name, email, created_at, updated_at FROM users WHERE id = ?"
	
	var user entity.User
	
	// QueryRow digunakan untuk query yang return 1 row
	// Scan langsung assign nilai ke struct fields
	err := r.db.QueryRow(query, id).Scan(
		&user.ID, 
		&user.Name, 
		&user.Email, 
		&user.CreatedAt, 
		&user.UpdatedAt,
	)
	
	if err != nil {
		// sql.ErrNoRows berarti data tidak ditemukan
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

// Create menambah user baru ke database
// Parameter: pointer User (akan dimodifikasi dengan ID yang baru)
func (r *userRepositoryImpl) Create(user *entity.User) error {
	// Query INSERT dengan NOW() untuk timestamp
	query := "INSERT INTO users (name, email, created_at, updated_at) VALUES (?, ?, NOW(), NOW())"
	
	// Exec digunakan untuk query yang tidak return rows (INSERT, UPDATE, DELETE)
	result, err := r.db.Exec(query, user.Name, user.Email)
	if err != nil {
		return err
	}

	// Get ID yang baru di-generate oleh auto increment
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// Set ID ke user object
	user.ID = int(id)
	return nil
}

// Update mengupdate data user di database
// Parameter: pointer User dengan data baru
func (r *userRepositoryImpl) Update(user *entity.User) error {
	// Query UPDATE dengan placeholder untuk parameter
	// NOW() akan auto-update updated_at column
	query := "UPDATE users SET name = ?, email = ?, updated_at = NOW() WHERE id = ?"
	
	_, err := r.db.Exec(query, user.Name, user.Email, user.ID)
	return err
}

// Delete menghapus user dari database berdasarkan ID
func (r *userRepositoryImpl) Delete(id int) error {
	// Query DELETE dengan WHERE clause
	query := "DELETE FROM users WHERE id = ?"
	
	_, err := r.db.Exec(query, id)
	return err
}