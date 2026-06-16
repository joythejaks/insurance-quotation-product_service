# Insurance Quotation - Product Service

The Product Service is a microservice responsible for managing the insurance product catalog, benefits, coverage plans, and the mapping between plans and benefits (_plan benefits_).

## 🚀 Key Features

- **Product Management**: CRUD operations for insurance products.
- **Benefit Management**: CRUD operations for master benefit data.
- **Plan Management**: CRUD operations for coverage plans associated with specific products.
- **Plan Benefits**: Configuration of benefit details and coverage limits for each plan.
- **API Documentation**: Integrated with Swagger UI.
- **Security**: Protected by JWT Middleware with Role-Based Access Control (RBAC).

## 🛠️ Technology Stack

- **Language**: Go (Golang)
- **Framework**: [Gin Gonic](https://gin-gonic.com/)
- **ORM**: [GORM](https://gorm.io/)
- **Database**: PostgreSQL
- **Logging**: Uber Zap Logger
- **API Docs**: Swaggo (Swagger 2.0)

## 📁 Project Structure

```text
product_service/
├── cmd/api/            # Application entry point (main.go)
├── docs/               # Automatically generated Swagger documentation
├── internal/
│   ├── config/         # Application configuration & env handling
│   ├── database/       # Database connection (Postgres)
│   ├── dto/            # Data Transfer Objects (Request/Response)
│   ├── handler/        # HTTP Handlers (Controllers)
│   ├── middleware/     # Auth & Error handling middleware
│   ├── model/          # GORM Models (Database Schema)
│   ├── repository/     # Data Access Layer
│   ├── router/         # API route registration
│   ├── service/        # Business Logic Layer
│   └── utils/          # Utility functions (Logger, Response formatter)
└── migrations/         # SQL database migration files
```

## ⚙️ Setup

1. **Prerequisites**:
   - Go 1.21 or higher.
   - PostgreSQL up and running.

2. **Environment Configuration**:
   Create a `.env` file in the root directory:

```env
   APP_PORT=8082
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_password
   DB_NAME=insurance_product_db
   JWT_SECRET=your_jwt_secret
```

## 🏃 Running the Application

1. **Install Dependencies**:

```bash
   go mod tidy
```

2. **Start the Server**:

```bash
   go run cmd/api/main.go
```

The application will run at `http://localhost:8082`. Database tables will be created automatically via GORM's `AutoMigrate` feature.

## 📖 API Documentation

Interactive API documentation is accessible via Swagger UI once the server is running:

URL: http://localhost:8082/swagger/index.html

If you make changes to the API annotations in the handlers, regenerate the documentation with:

```bash
swag init -g cmd/api/main.go
```

## 🔐 Authentication

Most endpoints (POST, PUT, DELETE) require an Authorization header:
`Authorization: Bearer <your_jwt_token>`

Tokens can be obtained from the `auth_service`. Ensure the user has the `ADMIN` role and the appropriate permissions (e.g., `manage_plans`) to access management endpoints.

---
