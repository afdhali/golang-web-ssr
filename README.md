# 📚 Golang Web CRUD dengan Template HTML

Project ini adalah contoh implementasi CRUD (Create, Read, Update, Delete) sederhana menggunakan Golang dengan HTML Template dan MySQL Database. Dibuat khusus untuk pemula yang ingin belajar web development dengan Golang.

## 🎯 Tujuan Project

Project ini dibuat untuk membantu pemula memahami:

- ✅ Struktur project Golang yang modular
- ✅ Koneksi database MySQL dengan connection pooling
- ✅ Pattern Repository untuk clean architecture
- ✅ HTML Template di Golang (Data, Action, Layout, Function)
- ✅ HTTP Handler dan Routing
- ✅ CRUD operations lengkap

## 📁 Struktur Project

```
project-structure/
├── main.go                     # Entry point aplikasi
├── config/
│   └── database.go            # Konfigurasi dan koneksi database
├── entity/
│   └── user.go                # Model/Entity User
├── repository/
│   └── user_repository.go     # Repository pattern untuk database operations
├── handler/
│   └── user_handler.go        # HTTP handlers untuk request/response
└── templates/
    ├── layout.gohtml          # Template layout utama
    ├── header.gohtml          # Component header
    ├── footer.gohtml          # Component footer
    ├── list.gohtml            # Halaman list users
    ├── create.gohtml          # Halaman create user
    └── edit.gohtml            # Halaman edit user
```

## 🏗️ Arsitektur Project

Project ini menggunakan **Clean Architecture** sederhana dengan pemisahan layer:

```
┌─────────────────────────────────────────┐
│           HTTP Handler Layer            │  <- handler/user_handler.go
│  (Menerima request, kirim response)     │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│         Repository Layer                │  <- repository/user_repository.go
│  (Business logic & database operations) │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│           Database Layer                │  <- config/database.go
│         (MySQL Connection)              │
└─────────────────────────────────────────┘
```

### Penjelasan Setiap Layer:

1. **Handler Layer** (`handler/`)

   - Menerima HTTP request dari user
   - Validasi input
   - Memanggil repository untuk operasi database
   - Render template HTML dengan data
   - Kirim HTTP response

2. **Repository Layer** (`repository/`)

   - Interface untuk database operations
   - Implementasi CRUD (Create, Read, Update, Delete)
   - Query SQL dikelola di sini
   - Return data ke handler

3. **Entity Layer** (`entity/`)

   - Model/Schema yang merepresentasikan table database
   - Struct dengan field yang mapping ke column database

4. **Config Layer** (`config/`)
   - Konfigurasi database connection
   - Connection pooling setup
   - Database helper functions

## 🚀 Cara Install & Menjalankan

### Prerequisites

Pastikan sudah terinstall:

- Go 1.21 atau lebih baru ([Download Go](https://golang.org/dl/))
- MySQL 8.0 atau lebih baru ([Download MySQL](https://dev.mysql.com/downloads/))
- Git ([Download Git](https://git-scm.com/))

### Step 1: Clone Repository

```bash
git clone https://github.com/username/golang-crud-template.git
cd golang-crud-template
```

### Step 2: Setup Database

1. Buka MySQL dan buat database baru:

```sql
CREATE DATABASE belajar-golang-db;
```

2. Gunakan database tersebut:

```sql
USE belajar-golang-db;
```

3. Buat table `users`:

```sql
CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

4. Insert sample data (opsional):

```sql
INSERT INTO users (name, email) VALUES
('John Doe', 'john@example.com'),
('Jane Smith', 'jane@example.com'),
('Bob Johnson', 'bob@example.com');
```

### Step 3: Konfigurasi Database Connection

Edit file `config/database.go` sesuai dengan setting MySQL Anda:

```go
// Sesuaikan username, password, host, port, dan database name
dsn := "root:root123@tcp(localhost:3306)/belajar-golang-db?parseTime=true&loc=Asia%2FJakarta"
```

Format DSN (Data Source Name):

```
username:password@tcp(host:port)/database_name?parseTime=true&loc=timezone
```

### Step 4: Install Dependencies

```bash
go mod init project-structure
go get github.com/go-sql-driver/mysql
go mod tidy
```

### Step 5: Jalankan Aplikasi

```bash
go run main.go
```

Jika berhasil, akan muncul output:

```
Database connected successfully
Server started at http://localhost:5050
```

### Step 6: Buka di Browser

Buka browser dan akses:

```
http://localhost:8080
```

## 📖 Fitur-Fitur

### 1. List Users (READ ALL)

- **URL**: `http://localhost:8080/users`
- **Method**: GET
- **Deskripsi**: Menampilkan semua data users dalam bentuk tabel
- **Template**: `list.gohtml`

### 2. Create User (CREATE)

- **URL**: `http://localhost:8080/users/create`
- **Method**: GET (form), POST (submit)
- **Deskripsi**: Form untuk menambah user baru
- **Template**: `create.gohtml`
- **Validasi**: Name dan Email wajib diisi

### 3. Edit User (UPDATE)

- **URL**: `http://localhost:8080/users/edit?id=1`
- **Method**: GET (form), POST (submit)
- **Deskripsi**: Form untuk edit data user existing
- **Template**: `edit.gohtml`
- **Validasi**: Name dan Email wajib diisi

### 4. Delete User (DELETE)

- **URL**: `http://localhost:8080/users/delete?id=1`
- **Method**: GET
- **Deskripsi**: Menghapus user berdasarkan ID
- **Konfirmasi**: Ada konfirmasi JavaScript sebelum delete

## 🎨 Template Golang Features

Project ini mengimplementasikan berbagai fitur template Golang:

### 1. Template Data

Mengirim data dari handler ke template:

```go
// Di handler
data := PageData{
    Title: "User Management",
    Users: users,
}
templates.ExecuteTemplate(w, "layout.gohtml", data)
```

```html
<!-- Di template -->
<h1>{{ .Title }}</h1>
```

### 2. Template Action

#### If-Else

```html
{{ if .Users }}
<p>Ada {{ .TotalUsers }} users</p>
{{ else }}
<p>Tidak ada users</p>
{{ end }}
```

#### Range (Loop)

```html
{{ range .Users }}
<tr>
  <td>{{ .Name }}</td>
  <td>{{ .Email }}</td>
</tr>
{{ end }}
```

#### Range dengan Index

```html
{{ range $index, $user := .Users }}
<tr>
  <td>{{ $index }}</td>
  <td>{{ $user.Name }}</td>
</tr>
{{ end }}
```

### 3. Template Layout

Menggunakan template inheritance dengan `define` dan `template`:

```html
<!-- layout.gohtml -->
{{ define "layout" }}
<html>
  <body>
    {{ template "header.gohtml" . }} {{ template "content.gohtml" . }} {{
    template "footer.gohtml" . }}
  </body>
</html>
{{ end }}
```

### 4. Template Function

Menambahkan custom function ke template:

```go
// Di handler
templates := template.New("").Funcs(template.FuncMap{
    "formatDate": func(t time.Time) string {
        return t.Format("02 Jan 2006 15:04")
    },
    "add": func(a, b int) int {
        return a + b
    },
}).ParseGlob("templates/*.gohtml")
```

```html
<!-- Di template -->
<p>Created: {{ formatDate .CreatedAt }}</p>
<p>Total: {{ add 5 3 }}</p>
```

### 5. XSS Protection Implementation

#### 🔒 Penambahan Fitur Keamanan - XSS Protection

XSS (Cross-Site Scripting) adalah vulnerability dimana attacker bisa inject malicious script ke dalam web page. Project ini sudah diupdate dengan XSS protection.

#### 📝 Apa itu XSS?

**Contoh serangan XSS:**

```
User input: <script>alert('Hacked!')</script>
Jika tidak di-escape, script ini akan dijalankan di browser user lain!
```

**Bahaya XSS:**

- Mencuri cookies/session
- Redirect ke website berbahaya
- Defacing website
- Keylogging

#### ✅ Cara Golang Melindungi dari XSS

##### 1. Auto-Escape di HTML Template

Golang `html/template` sudah otomatis escape HTML secara default:

```go
// PENTING: Gunakan html/template, BUKAN text/template
import "html/template"  // ✅ Correct - Auto escape
// import "text/template" // ❌ Wrong - Tidak auto escape
```

**Cara kerja auto-escape:**

```html
<!-- User input: <script>alert('XSS')</script> -->
<!-- Output di browser: -->
&lt;script&gt;alert(&#39;XSS&#39;)&lt;/script&gt;

<!-- Script tidak dijalankan, hanya ditampilkan sebagai text -->
```

##### 2. Context-Aware Escaping

Golang template pintar untuk escape berdasarkan context:

```html
<!-- HTML Context -->
<div>{{ .Name }}</div>
<!-- Auto escape: < menjadi &lt;, > menjadi &gt; -->

<!-- Attribute Context -->
<input value="{{ .Email }}" />
<!-- Auto escape: " menjadi &#34; -->

<!-- JavaScript Context -->
<script>
  var name = "{{ .Name }}";
</script>
<!-- Auto escape untuk JS string -->

<!-- URL Context -->
<a href="{{ .URL }}">Link</a>
<!-- Auto escape untuk URL -->
```

## 🔍 Penjelasan Code Detail

### Repository Pattern

Repository pattern memisahkan business logic dari data access logic:

**Interface** (Kontrak):

```go
type UserRepository interface {
    FindAll() ([]entity.User, error)
    FindById(id int) (*entity.User, error)
    Create(user *entity.User) error
    Update(user *entity.User) error
    Delete(id int) error
}
```

**Implementasi**:

```go
type userRepositoryImpl struct {
    db *sql.DB
}

func (r *userRepositoryImpl) FindAll() ([]entity.User, error) {
    // Query database
    // Return hasil
}
```

**Keuntungan**:

- ✅ Mudah untuk testing (bisa di-mock)
- ✅ Loose coupling antara layer
- ✅ Code lebih clean dan maintainable
- ✅ Mudah untuk ganti implementasi (misal dari MySQL ke PostgreSQL)

### Dependency Injection

Project ini menggunakan Dependency Injection pattern:

```go
// Di main.go
db := config.GetDatabase()                 // Buat database connection
userHandler := handler.NewUserHandler(db)  // Inject ke handler

// Di handler
func NewUserHandler(db *sql.DB) *UserHandler {
    userRepo := repository.NewUserRepository(db)  // Inject ke repository
    return &UserHandler{
        userRepo: userRepo,
    }
}
```

**Keuntungan**:

- ✅ Tidak ada global variable
- ✅ Mudah untuk testing
- ✅ Flexible dan modular

### Connection Pooling

Database connection pooling untuk performa optimal:

```go
db.SetMaxIdleConns(10)                    // Koneksi idle yang disimpan
db.SetMaxOpenConns(100)                   // Max koneksi yang bisa dibuka
db.SetConnMaxLifetime(60 * time.Minute)   // Lifetime koneksi
db.SetConnMaxIdleTime(10 * time.Minute)   // Idle time sebelum ditutup
```

**Benefit**:

- ✅ Performance lebih baik (reuse connection)
- ✅ Tidak perlu buat koneksi baru terus
- ✅ Prevent database overload

## 🛠️ Troubleshooting

### Error: "Access denied for user 'root'@'localhost'"

**Solusi**: Username atau password MySQL salah. Edit di `config/database.go`:

```go
dsn := "your_username:your_password@tcp(localhost:3306)/belajar-golang-db?parseTime=true"
```

### Error: "Unknown database 'belajar-golang-db'"

**Solusi**: Database belum dibuat. Jalankan:

```sql
CREATE DATABASE belajar-golang-db;
```

### Error: "Table 'users' doesn't exist"

**Solusi**: Table belum dibuat. Jalankan SQL create table di atas.

### Error: "dial tcp: lookup localhost: no such host"

**Solusi**: MySQL belum running. Start MySQL service:

```bash
# Windows
net start MySQL80

# Mac/Linux
sudo systemctl start mysql
```

### Error: "cannot find package"

**Solusi**: Dependencies belum terinstall. Jalankan:

```bash
go mod download
go mod tidy
```

### Server tidak bisa diakses

**Solusi**:

1. Cek apakah port 8080 sudah digunakan aplikasi lain
2. Ganti port di `main.go`:

```go
log.Fatal(http.ListenAndServe(":9090", mux))  // Ganti ke port lain
```

## 📚 Belajar Lebih Lanjut

### Resource Golang

- [Go Official Documentation](https://golang.org/doc/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go)

### Resource Database

- [MySQL Tutorial](https://www.mysqltutorial.org/)
- [SQL Basics](https://www.w3schools.com/sql/)

### Resource HTML Template

- [Go Template Documentation](https://pkg.go.dev/html/template)
- [Text Template Tutorial](https://golang.org/pkg/text/template/)

## 🎓 Konsep yang Dipelajari

Dengan mengerjakan project ini, Anda akan memahami:

1. **Golang Basics**

   - Package & Import
   - Struct & Interface
   - Pointer & Reference
   - Error Handling
   - Goroutines (connection pooling)

2. **Web Development**

   - HTTP Server & Handler
   - Routing
   - Request & Response
   - Form Handling
   - Query Parameters

3. **Database**

   - Connection & Pooling
   - CRUD Operations
   - SQL Query
   - Prepared Statements
   - Transaction (optional)

4. **Architecture Pattern**

   - Clean Architecture
   - Repository Pattern
   - Dependency Injection
   - Separation of Concerns

5. **Template Engine**
   - Data Binding
   - Control Flow (if, range)
   - Template Inheritance
   - Custom Functions
   - Partial Templates

## 🔄 Next Steps

Setelah memahami project ini, Anda bisa:

1. **Tambah fitur baru**:

   - Pagination
   - Search & Filter
   - Sorting
   - Authentication & Authorization
   - Upload Photo Profile

2. **Improve architecture**:

   - Add Service Layer
   - Add Validation Layer
   - Add Middleware (logging, auth)
   - Add Error Handler

3. **Database advanced**:

   - Transaction
   - Join Tables (relational)
   - Migration Tool
   - Seeder

4. **Testing**:

   - Unit Testing
   - Integration Testing
   - Mock Repository

5. **Deployment**:
   - Dockerize aplikasi
   - Deploy ke cloud (Heroku, AWS, GCP)
   - CI/CD Pipeline

## 🤝 Kontribusi

Jika Anda menemukan bug atau ingin menambah fitur:

1. Fork repository ini
2. Buat branch baru (`git checkout -b feature/amazing-feature`)
3. Commit perubahan (`git commit -m 'Add some amazing feature'`)
4. Push ke branch (`git push origin feature/amazing-feature`)
5. Buat Pull Request

## 📝 License

Project ini menggunakan MIT License - bebas digunakan untuk belajar dan project pribadi.

## 👨‍💻 Author

Dibuat dengan ❤️ untuk membantu teman-teman pemula belajar Golang

---

**Happy Coding! 🚀**

Semoga project ini bermanfaat untuk pembelajaran Anda. Jangan lupa ⭐ star repository ini jika membantu!
