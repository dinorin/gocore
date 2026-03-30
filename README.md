# GoCore Backend Base (Lightweight & Modular)

A high-performance, ultra-lightweight REST API boilerplate built with **Clean Architecture (Hexagonal Architecture)**. Designed to be stateless, scalable, and modular with **Lazy-Loading** capability.

## 🚀 Key Features

- **Standard REST API:** Built with `go-chi/chi` for minimal overhead and routing speed.
- **Lazy-Loading Container:** Services (DB, Redis, Auth, Cloud Plugins) only initialize when first called in code.
- **Stateless Authentication:** Supports **JWT** and **OAuth2 (Google Login)** out-of-the-box.
- **Lightweight Infrastructure:** Uses `database/sql` (standard lib) for performance, avoiding heavy ORMs like GORM.
- **Distributed Caching:** Integrated Redis with lazy initialization.
- **Plugin-Oriented:** Easily swap cloud providers (GCP/AWS) or social logins via well-defined interfaces.
- **Dockerized:** Multi-stage Docker build resulting in a **< 20MB** production image.

## 📂 Project Structure

```text
├── cmd/api/            # Entry point (Main)
├── config/             # Configuration & .env loader (Viper)
├── internal/
│   ├── app/            # Service Registry (Lazy-Loading Container)
│   ├── domain/         # Business Models & Interfaces (Core Contracts)
│   ├── infrastructure/ # Data Sources (Postgres, Redis, External APIs)
│   ├── transport/http/ # HTTP Handlers & Middlewares
│   └── usecase/        # Business Logic (Interactions)
├── migrations/         # SQL Schema files
├── .env.example        # Environment variable templates
└── Dockerfile          # Production-ready multi-stage build
```

## 🛠 Setup & Run

### 1. Configure Environment
Copy `.env.example` to `.env` and update your `DB_URL` and `REDIS_URL`.

```bash
cp .env.example .env
```

### 2. Run with Docker (Recommended)
```bash
docker compose up -d
```

### 3. Run Locally (Development)
```bash
go mod tidy
go run cmd/api/main.go
```

## 🔌 Adding Plugins
To add a new cloud provider (e.g., AWS S3):
1. Define the implementation in `internal/infrastructure/external/`.
2. Satisfy the interface in `internal/domain/interfaces.go`.
3. Register it in `internal/app/container.go` for lazy loading.

## 📄 License
This project is open-source and ready for customization.
