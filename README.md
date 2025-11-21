# Mini Facebook Feed API (Go + Clean Architecture)

A RESTful API for a simple social network feed, implemented in **Golang** using **Clean Architecture**.
Supports both **In-Memory** storage (default) and **PostgreSQL** (ready to switch).

## Features
- **Clean Architecture:** Handler -> Service -> Repository
- **In-Memory Storage:** Thread-safe implementation using `sync.RWMutex`
- **Dependency Injection:** Easily switch between Memory and Database
- **Unit/Integration Testing:** Comprehensive test cases
- **RESTful API:**
  - Create Post
  - Follow/Unfollow User
  - Like/Unlike Post
  - Comment on Post
  - **Get Feed** (Aggregated from followed users, sorted by time)

## Tech Stack
- **Language:** Go (Golang)
- **Framework:** Fiber v2
- **Testing:** Testify
- **Architecture:** Layered / Hexagonal

## How to Run

### 1. Run with In-Memory Storage (Default)
No database required. Just run:
```bash
go mod tidy
go run cmd/api/main.go