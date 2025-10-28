package handlers

import (
	"database/sql"
	"html"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"github.com/afdhali/golang-web-ssr/entity"
	"github.com/afdhali/golang-web-ssr/repositories"
)

// PageData adalah struct untuk data yang dikirim ke template
// Struct ini menyatukan semua data yang dibutuhkan oleh template
type PageData struct {
	Title       string        // Judul halaman
	Message     string        // Pesan notifikasi (success/error)
	MessageType string        // Tipe pesan: success, error, info
	Users       []entity.User // List users untuk halaman list
	User        *entity.User  // Single user untuk halaman edit
	TotalUsers  int           // Total jumlah users
}

// UserHandler adalah struct yang handle semua HTTP request untuk User
// Menggunakan repository pattern untuk akses database
type UserHandler struct {
	userRepo  repositories.UserRepository
	templates *template.Template
}

// NewUserHandler adalah constructor untuk membuat instance UserHandler
// Parameter db di-inject untuk membuat repository
func NewUserHandler(db *sql.DB) *UserHandler {
	// Inisialisasi repository dengan database connection
	userRepo := repositories.NewUserRepository(db)
	
	// Parse semua template files dengan custom functions
	templates := template.Must(template.New("").Funcs(template.FuncMap{
		// Function untuk format tanggal
		"formatDate": func(t interface{}) string {
			// Type assertion untuk convert interface{} ke time.Time
			// time, ok := t.(time.Time)
			// if !ok {
			// 	return ""
			// }
			// return time.Format("02 Jan 2006 15:04")
			return "formatted date" // Simplified untuk example
		},
		// Function untuk penjumlahan
		"add": func(a, b int) int {
			return a + b
		},
	}).ParseGlob("templates/*.gohtml"))

	return &UserHandler{
		userRepo:  userRepo,
		templates: templates,
	}
}

// ListUsers handler untuk menampilkan list semua users (READ ALL)
// Method: GET
// Route: /users
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// Ambil semua users dari repository
	users, err := h.userRepo.FindAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get message dari query parameter (untuk notifikasi setelah create/update/delete)
	message := r.URL.Query().Get("message")
	messageType := r.URL.Query().Get("type")

	// Prepare data untuk dikirim ke template
	data := PageData{
		Title:       "User Management",
		Message:     message,
		MessageType: messageType,
		Users:       users,
		TotalUsers:  len(users),
	}

	// Execute template layout.gohtml dengan data
	h.templates.ExecuteTemplate(w, "layout.gohtml", data)
}

// CreateUserForm handler untuk menampilkan form create user (GET)
// Method: GET
// Route: /users/create
func (h *UserHandler) CreateUserForm(w http.ResponseWriter, r *http.Request) {
	// Prepare data untuk template
	data := PageData{
		Title: "Create New User",
	}

	// Execute template create.gohtml
	h.templates.ExecuteTemplate(w, "create.gohtml", data)
}

// CreateUser handler untuk proses create user (POST)
// Method: POST
// Route: /users/store
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Validasi HTTP method harus POST
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/users", http.StatusSeeOther)
		return
	}

	// Parse form data dari request
	name := r.FormValue("name")
	email := r.FormValue("email")

	// ✅ SANITASI INPUT - Trim whitespace
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	// Validasi input tidak boleh kosong
	if name == "" || email == "" {
		data := PageData{
			Title:       "Create New User",
			Message:     "Name and Email are required!",
			MessageType: "error",
		}
		h.templates.ExecuteTemplate(w, "create.gohtml", data)
		return
	}

	// ✅ VALIDASI PANJANG INPUT - Prevent DoS attack
	if len(name) > 255 || len(email) > 255 {
		data := PageData{
			Title:       "Create New User",
			Message:     "Name or Email is too long (max 255 characters)!",
			MessageType: "error",
		}
		h.templates.ExecuteTemplate(w, "create.gohtml", data)
		return
	}

	// ✅ VALIDASI EMAIL FORMAT - Basic email validation
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		data := PageData{
			Title:       "Create New User",
			Message:     "Invalid email format!",
			MessageType: "error",
		}
		h.templates.ExecuteTemplate(w, "create.gohtml", data)
		return
	}

	// ✅ XSS PROTECTION - Manual escape (optional, karena template sudah auto-escape)
	// Ini untuk extra layer of security di database
	name = html.EscapeString(name)
	email = html.EscapeString(email)

	// Buat instance User baru dengan constructor
	user := entity.NewUser(name, email)

	// Simpan ke database melalui repository
	err := h.userRepo.Create(user)
	if err != nil {
		data := PageData{
			Title:       "Create New User",
			Message:     "Failed to create user: " + err.Error(),
			MessageType: "error",
		}
		h.templates.ExecuteTemplate(w, "create.gohtml", data)
		return
	}

	// Redirect ke list users dengan success message
	http.Redirect(w, r, "/users?message=User created successfully&type=success", http.StatusSeeOther)
}

// EditUserForm handler untuk menampilkan form edit user (GET)
// Method: GET
// Route: /users/edit?id=1
func (h *UserHandler) EditUserForm(w http.ResponseWriter, r *http.Request) {
	// Get user ID dari query parameter
	idStr := r.URL.Query().Get("id")
	
	// Convert string ID ke integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Redirect(w, r, "/users?message=Invalid user ID&type=error", http.StatusSeeOther)
		return
	}

	// Find user by ID dari repository
	user, err := h.userRepo.FindById(id)
	if err != nil {
		http.Redirect(w, r, "/users?message=Error finding user&type=error", http.StatusSeeOther)
		return
	}

	// Cek jika user tidak ditemukan
	if user == nil {
		http.Redirect(w, r, "/users?message=User not found&type=error", http.StatusSeeOther)
		return
	}

	// Prepare data untuk template
	data := PageData{
		Title: "Edit User",
		User:  user,
	}

	// Execute template edit.gohtml
	h.templates.ExecuteTemplate(w, "edit.gohtml", data)
}

// UpdateUser handler untuk proses update user (POST)
// Method: POST
// Route: /users/update
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	// Validasi HTTP method harus POST
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/users", http.StatusSeeOther)
		return
	}

	// Parse form data
	idStr := r.FormValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Redirect(w, r, "/users?message=Invalid user ID&type=error", http.StatusSeeOther)
		return
	}

	name := r.FormValue("name")
	email := r.FormValue("email")

	// ✅ SANITASI INPUT - Trim whitespace
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	// Validasi input tidak boleh kosong
	if name == "" || email == "" {
		// Get user data untuk tampilkan kembali di form
		user, _ := h.userRepo.FindById(id)
		
		data := PageData{
			Title:       "Edit User",
			Message:     "Name and Email are required!",
			MessageType: "error",
			User:        user,
		}
		h.templates.ExecuteTemplate(w, "edit.gohtml", data)
		return
	}

	// ✅ VALIDASI PANJANG INPUT
	if len(name) > 255 || len(email) > 255 {
		user, _ := h.userRepo.FindById(id)
		data := PageData{
			Title:       "Edit User",
			Message:     "Name or Email is too long (max 255 characters)!",
			MessageType: "error",
			User:        user,
		}
		h.templates.ExecuteTemplate(w, "edit.gohtml", data)
		return
	}

	// ✅ VALIDASI EMAIL FORMAT
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		user, _ := h.userRepo.FindById(id)
		data := PageData{
			Title:       "Edit User",
			Message:     "Invalid email format!",
			MessageType: "error",
			User:        user,
		}
		h.templates.ExecuteTemplate(w, "edit.gohtml", data)
		return
	}

	// ✅ XSS PROTECTION - Manual escape
	name = html.EscapeString(name)
	email = html.EscapeString(email)

	// Buat user object dengan data baru
	user := &entity.User{
		ID:    id,
		Name:  name,
		Email: email,
	}

	// Update ke database melalui repository
	err = h.userRepo.Update(user)
	if err != nil {
		http.Redirect(w, r, "/users?message=Failed to update user&type=error", http.StatusSeeOther)
		return
	}

	// Redirect ke list dengan success message
	http.Redirect(w, r, "/users?message=User updated successfully&type=success", http.StatusSeeOther)
}

// DeleteUser handler untuk delete user
// Method: GET
// Route: /users/delete?id=1
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	// Get user ID dari query parameter
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Redirect(w, r, "/users?message=Invalid user ID&type=error", http.StatusSeeOther)
		return
	}

	// ✅ VALIDASI ID - Pastikan ID valid (positive number)
	if id <= 0 {
		http.Redirect(w, r, "/users?message=Invalid user ID&type=error", http.StatusSeeOther)
		return
	}

	// ✅ OPTIONAL: Cek apakah user exists sebelum delete
	user, err := h.userRepo.FindById(id)
	if err != nil || user == nil {
		http.Redirect(w, r, "/users?message=User not found&type=error", http.StatusSeeOther)
		return
	}

	// Delete dari database melalui repository
	err = h.userRepo.Delete(id)
	if err != nil {
		http.Redirect(w, r, "/users?message=Failed to delete user&type=error", http.StatusSeeOther)
		return
	}

	// Redirect ke list dengan success message
	http.Redirect(w, r, "/users?message=User deleted successfully&type=success", http.StatusSeeOther)
}