# Go Age Calculator API

A high-performance RESTful API built with Go (Fiber) that manages user records and dynamically calculates a user's exact age at request-time based on their Date of Birth.

## Core Architecture
* **Framework:** GoFiber v2
* **Database Layer:** PostgreSQL + SQLC (Raw SQL to type-safe Go)
* **Validation:** go-playground/validator/v10
* **Logging:** Uber Zap (Structured JSON logging)

## Features Included
* **Dynamic Age Calculation:** Adheres strictly to the requirement of not storing age statically. Computes exact age accounting for leap years and month/day offsets.
* **Pagination Support:** Implemented `limit` and `offset` query parameters on `GET /users`.
* **Custom Middleware:** Injects `X-Request-Id` headers and logs HTTP request duration metrics to standard output.
* **Unit Tested:** Business logic (`service.CalculateAge`) contains distinct test cases.
* **Dockerized:** Full multi-container setup using Docker Compose.

---

## Running the Application (Docker)

The fastest way to spin up the API and the Database simultaneously is via Docker.

1. Ensure Docker is installed and running.
2. In the root directory, execute:
   ```bash
   docker-compose up --build
3. Initialize the Database
Because this setup uses an isolated Docker database volume, you must create the users table before firing API requests. Leave the server running and execute this in a second terminal:

Bash
docker-compose exec db psql -U postgres -d postgres -c "CREATE TABLE IF NOT EXISTS users (id SERIAL PRIMARY KEY, name TEXT NOT NULL, dob DATE NOT NULL);"
Testing the API
You can verify the entire CRUD lifecycle and dynamic age calculation using the following curl commands:

1. Create a User

Bash
curl -X POST http://localhost:3000/users \
-H "Content-Type: application/json" \
-d '{"name": "Alice", "dob": "1990-05-10"}'
2. Fetch User & Verify Dynamic Age

Bash
curl -X GET http://localhost:3000/users/1
3. Update User

Bash
curl -X PUT http://localhost:3000/users/1 \
-H "Content-Type: application/json" \
-d '{"name": "Alice Updated", "dob": "1991-05-10"}'
4. List Users (With Pagination)

Bash
curl -X GET "http://localhost:3000/users?limit=10&offset=0"
5. Delete User

Bash
curl -X DELETE http://localhost:3000/users/1
Running Unit Tests
To execute the table-driven tests for the dynamic age calculation logic (requires Go installed locally):

Bash
go test ./internal/service -v

Run these three commands in your terminal to sync it:
```bash
git add README.md
git commit -m "docs: finalize complete README instructions"
git push origin main