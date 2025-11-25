# Backend – News & Communication API

Go backend for the News & Communication platform.

## Structure

```
backend/
├── cmd/api/              # Application entry point
├── internal/
│   ├── news/            # News module (handlers, repository, types)
│   ├── middleware/      # HTTP middleware (RLS, auth, etc.)
│   └── database/        # Database connection management
├── migrations/          # SQL migrations
├── go.mod
└── go.sum
```

## Prerequisites

- Go 1.21+
- PostgreSQL 15+

## Tech Stack

- **Router**: [Chi](https://github.com/go-chi/chi) v5 - Lightweight, idiomatic HTTP router
- **Database**: PostgreSQL with `lib/pq` driver
- **Architecture**: Repository pattern with clean separation of concerns

## Configuration

Create a `.env` file in the `backend/` directory (see `.env.example`):

```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=kommunikasjon
DB_SSLMODE=disable
PORT=8080
```

## Setup

1. Install dependencies:
```bash
go mod download
```

2. Run database migrations:
```bash
psql -U postgres -d kommunikasjon -f migrations/001_create_news_tables.sql
```

3. (Optional) Load seed data for development:
```bash
psql -U postgres -d kommunikasjon -f migrations/seed_dev_data.sql
```

## Running

Start the API server:

```bash
go run cmd/api/main.go
```

The API will be available at `http://localhost:8080`

## Testing

For development/testing without JWT auth, you can set the company ID via header:

```bash
curl -H "X-Company-ID: <your-company-uuid>" http://localhost:8080/api/news/posts
```

## API Endpoints

### Implemented

- `GET /api/news/posts` - List posts with filtering and pagination
  - Query params: `category`, `priority`, `search`, `page`, `pageSize`, `segmentId`

### Planned (Routes registered, handlers return 501 Not Implemented)

- `GET /api/news/posts/{id}` - Get single post
- `POST /api/news/posts` - Create post
- `PATCH /api/news/posts/{id}` - Update post
- `DELETE /api/news/posts/{id}` - Delete post
- `GET /api/news/posts/{id}/comments` - List comments
- `POST /api/news/posts/{id}/comments` - Create comment
- `DELETE /api/news/comments/{commentId}` - Delete comment
- `POST /api/news/posts/{id}/reactions` - Add reaction
- `DELETE /api/news/reactions/{reactionId}` - Remove reaction
- `POST /api/news/posts/{id}/read` - Mark as read
- `GET /api/news/posts/{id}/stats` - Post stats
- `GET /api/news/stats/overview` - Overview stats
- `GET /api/news/segments` - List segments

## Notes

- RLS (Row Level Security) is enabled on all tables
- The middleware sets `app.current_company_id` per request based on JWT token
- For development, use `X-Company-ID` header until JWT auth is integrated
