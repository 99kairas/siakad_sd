# SIAKAD SD - Clean Architecture

Sistem Informasi Akademik SD menggunakan Clean Architecture dengan Go.

## Struktur Folder

```
siakad_sd/
├── cmd/
│   └── api/                    # Entry point aplikasi
│       └── main.go
├── internal/
│   ├── domain/                 # Domain Layer (Business Entities & Interfaces)
│   │   ├── entity/            # Business entities
│   │   └── repository/        # Repository interfaces
│   ├── usecase/               # Use Case Layer (Business Logic)
│   ├── repository/            # Repository Implementation
│   │   └── postgres/          # PostgreSQL implementation
│   ├── delivery/              # Delivery Layer (Controllers/Handlers)
│   │   └── http/
│   │       ├── handler/       # HTTP handlers
│   │       ├── middleware/    # HTTP middlewares
│   │       └── router/        # Route definitions
│   └── dto/                   # Data Transfer Objects
├── pkg/                       # Public packages
│   ├── database/              # Database connection
│   ├── response/              # Response helpers
│   └── utils/                 # Utility functions
├── config/                    # Configuration
└── .env                       # Environment variables
```

## Layer Architecture

### 1. Domain Layer (`internal/domain/`)
- **Entity**: Model bisnis utama
- **Repository Interface**: Kontrak untuk akses data

### 2. Use Case Layer (`internal/usecase/`)
- Berisi business logic aplikasi
- Menggunakan repository interface (tidak tahu implementasinya)
- Independent dari framework

### 3. Repository Layer (`internal/repository/`)
- Implementasi dari repository interface
- Berisi query database
- Bisa diganti dengan implementasi lain (MySQL, MongoDB, etc.)

### 4. Delivery Layer (`internal/delivery/`)
- **Handler**: Menangani HTTP request/response
- **Middleware**: Authentication, logging, etc.
- **Router**: Route definitions

### 5. DTO Layer (`internal/dto/`)
- Request/Response structures
- Validation rules

## Setup

### 🐳 Docker Setup (Recommended)

Cara paling mudah untuk menjalankan aplikasi dengan Docker:

```bash
# 1. Copy .env.example ke .env
cp .env.example .env

# 2. Build dan jalankan dengan Docker Compose
docker-compose up -d

# 3. Lihat logs
docker-compose logs -f app

# 4. Stop containers
docker-compose down
```

Aplikasi akan berjalan di `http://localhost:8080`  
pgAdmin tersedia di `http://localhost:5050` (admin@siakad.com / admin)

### 💻 Local Setup (Without Docker)

Untuk development tanpa Docker:

```bash
# 1. Copy .env.example ke .env
cp .env.example .env

# 2. Update konfigurasi di .env (sesuaikan DB_HOST, DB_USER, dll)

# 3. Pastikan PostgreSQL sudah running

# 4. Install dependencies
go mod tidy

# 5. Run aplikasi (auto migration akan berjalan otomatis)
go run cmd/api/main.go

# Atau menggunakan Makefile
make run
```

### 📊 Database Migration

Auto migration akan berjalan otomatis saat aplikasi start. Jika ingin manual:

```go
// Sudah otomatis di cmd/api/main.go
database.RunMigrations(db)
```

Untuk menambah entity baru ke migration, edit `pkg/database/migration.go`

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register user baru
- `POST /api/v1/auth/login` - Login

### Users (Protected)
- `GET /api/v1/users` - Get all users
- `GET /api/v1/users/:id` - Get user by ID
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user

### Pegawai (Protected)
- `POST /api/v1/pegawai` - Create pegawai baru
- `GET /api/v1/pegawai` - Get all pegawai
- `GET /api/v1/pegawai/:id` - Get pegawai by ID
- `PUT /api/v1/pegawai/:id` - Update pegawai
- `DELETE /api/v1/pegawai/:id` - Delete pegawai

### Siswa (Protected)
- `POST /api/v1/siswa` - Create siswa baru
- `GET /api/v1/siswa` - Get all siswa
- `GET /api/v1/siswa/:id` - Get siswa by ID
- `PUT /api/v1/siswa/:id` - Update siswa
- `DELETE /api/v1/siswa/:id` - Delete siswa

## Example Request/Response

### Create Pegawai
```bash
curl -X POST http://localhost:8080/api/v1/pegawai \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "nip": "198501012010011001",
    "nik": "3201010101850001",
    "nama_lengkap": "Budi Santoso",
    "jenis_kelamin": "L",
    "email": "budi@example.com"
  }'
```

### Create Siswa
```bash
curl -X POST http://localhost:8080/api/v1/siswa \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "nisn": "0012345678",
    "nis": "2023001",
    "nama_lengkap": "Ahmad Fauzi",
    "jenis_kelamin": "L",
    "tanggal_lahir": "2015-05-15"
  }'
```

## Dependency Flow

```
Handler → UseCase → Repository → Database
   ↓         ↓          ↓
  DTO    Interface   Entity
```

## 🛠️ Available Commands (Makefile)

```bash
make help           # Show all available commands
make build          # Build the application
make run            # Run the application
make test           # Run tests
make clean          # Clean build artifacts
make docker-build   # Build Docker image
make docker-up      # Start Docker containers
make docker-down    # Stop Docker containers
make docker-logs    # View Docker logs
```

## 📦 Models vs Entity

Lihat [MODELS_VS_ENTITY.md](MODELS_VS_ENTITY.md) untuk penjelasan lengkap.

**TL;DR:** 
- Folder `models/` = Legacy (bisa dihapus)
- Folder `internal/domain/entity/` = Yang dipakai sekarang
- Keduanya sama-sama struktur data, tapi entity mengikuti Clean Architecture

### Keuntungan Clean Architecture:
1. **Independence**: Setiap layer independent
2. **Testability**: Mudah untuk testing
3. **Flexibility**: Mudah mengganti database atau framework
4. **Maintainability**: Code lebih organized dan mudah di-maintain
5. **Scalability**: Mudah untuk scale aplikasi

### Keuntungan Docker:
1. **Consistency**: Environment yang sama di semua tempat
2. **Easy Setup**: Satu command untuk setup semua
3. **Isolation**: Aplikasi terisolasi dari sistem host
4. **Scalability**: Mudah untuk scale dengan Docker Swarm/Kubernetes
