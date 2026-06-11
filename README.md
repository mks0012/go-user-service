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