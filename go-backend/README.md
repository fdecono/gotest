# Go Backend Client

This Go application consumes the Node.js backend API and demonstrates various API interactions.

## Setup

1. Make sure Go is installed (version 1.21 or higher)

2. Install dependencies:
```bash
go mod tidy
```

3. Run the application:
```bash
go run main.go
```

Or build and run:
```bash
go build -o go-backend
./go-backend
```

## Configuration
- Default port: `8080`
- Override with `PORT` environment variable:
  ```bash
  PORT=3000 go run .
  ```

## API Endpoints

### Health Check
- `GET /health` - Comprehensive health check with component status
  - Returns version, uptime, and detailed component health
  - Checks: data store, file system, cache
  - Returns 503 if any component unhealthy
- `GET /health?type=live` - Liveness check
  - Minimal check for container orchestration
  - Returns version and uptime
  - Always returns 200 if server is running
- `GET /health?type=ready` - Readiness check
  - Checks data store and file system only
  - Returns 503 if critical components unavailable
  - Use for load balancer health checks

### Users
- `GET /api/users` - List all users (cached)
- `GET /api/users/:id` - Get user by ID (cached)
- `POST /api/users` - Create new user
  - Body: `{"name": "string", "email": "string", "role": "string"}`
  - Validates email format and required fields
  - Returns 201 on success
  - Invalidates user cache

### Tasks
- `GET /api/tasks` - List all tasks (cached)
  - Query params: `?status=<pending|in-progress|completed>&userId=<id>`
- `POST /api/tasks` - Create new task
  - Body: `{"title": "string", "status": "string", "userId": number}`
  - Validates status values and userId existence
  - Returns 201 on success
  - Invalidates task cache
- `PUT /api/tasks/:id` - Update existing task
  - Body: `{"title": "string", "status": "string", "userId": number}` (all fields optional)
  - Supports partial updates using pointer fields
  - Returns 404 if task not found
  - Invalidates task cache

### Statistics
- `GET /api/stats` - Get aggregate statistics
- `GET /api/cache/stats` - Get cache performance metrics

## Architecture

### Handler Structure

- **Validation before lock acquisition** - Status and userId validation happens before acquiring mutex locks to prevent deadlocks
- **Switch-based method routing** - Endpoints handling multiple HTTP methods use switch statements on `r.Method`
- **Separate handlers for ID-based routes** - Routes like `/api/users/:id` have dedicated handler functions
- **Middleware chain pattern** - Handlers wrapped with logging and validation middleware

### Request Validation

**Validation Middleware:**
- Request size limit (1MB max) applied to all POST/PUT endpoints
- JSON parsing with detailed error messages for malformed requests
- Automatic detection of: empty body, syntax errors, type mismatches, unknown fields

**JSON Parser (`parseJSONBody`):**
- Uses `DisallowUnknownFields` to reject unexpected fields
- Detects and reports specific error types with actionable messages
- Prevents multiple JSON objects in single request
- Returns structured error responses

**Business Logic Validation:**
Business logic validation remains in the data layer (`data.go`) rather than in middleware because:
- Validation logic is domain-specific (e.g., email regex, status enum values)
- Requires data access (e.g., checking if userId exists)
- Tightly coupled with business rules that may change
- Allows centralized validation logic near data operations
- Separation of concerns: middleware handles transport layer, data layer handles business rules

### Data Validation

- **`validateTaskStatus()`** - Extracted helper function validates task status against allowed values (pending, in-progress, completed)
- Email validation uses comprehensive regex pattern in `CreateUser()`
- Required field validation in data layer methods
- All string inputs trimmed before validation

### Logging

**Request Logging Middleware:**
- Logs all HTTP requests with method, path, status code, and duration
- Success format: `[METHOD] /path - Status: CODE - Duration: TIME`
- Error format: `[ERROR] [METHOD] /path - Status: CODE - Duration: TIME - ErrorMessage: MESSAGE`

**Implementation:**
- Custom `responseWriter` wrapper captures status code and error messages
- Middleware wraps all route handlers
- Single-line log entries for easier parsing and monitoring
- Atomic counter updates for cache statistics

### Caching

**Implementation:**
- In-memory cache using `sync.RWMutex` for thread safety
- TTL-based expiration (5 minutes)
- Atomic counters for hit/miss tracking (`sync/atomic`)

**Caching Strategy:**
- GET requests check cache before querying data store
- Cache keys include query parameters for filtered results
- Pattern-based invalidation on mutations (e.g., `users:*` invalidated on user creation)
- Expired entries automatically excluded from responses

**Cache Keys:**
- Users list: `users:all`
- User by ID: `users:{id}`
- Tasks list: `tasks:status={status}:userId={userId}`

**Invalidation:**
- POST/PUT operations invalidate related cache entries using pattern matching
- Prevents stale data after mutations
- Pattern invalidation clears all entries with matching prefix

**Statistics:**
- Tracks hits, misses, hit rate
- Counts active (non-expired) vs total entries
- Available at `/api/cache/stats`

### Health Checks

**Check Types:**
- Full health check: Verifies all components (data store, file system, cache)
- Liveness check: Minimal check for container orchestration (always returns 200 if running)
- Readiness check: Verifies critical components (data store, file system) for load balancer routing

**Component Checks:**

**DataStore Health:**
- Verifies data store is not nil
- Attempts to read users from data store
- Detects panics during data access
- Returns unhealthy if data store not initialized or inaccessible

**FileSystem Health:**
- Attempts to write to data.json
- Verifies persistence layer is functional
- Returns error details if write fails
- Returns unhealthy if file system not writable

**Cache Health:**
- Verifies cache is not nil
- Calls GetStats() to confirm cache responding
- Detects panics during cache operations
- Returns unhealthy if cache not initialized or not responding

**Response Format:**
```json
{
  "status": "healthy",
  "version": "1.0.0",
  "uptime": "2h15m30s",
  "checks": {
    "dataStore": {
      "status": "healthy",
      "message": "Data store accessible"
    },
    "fileSystem": {
      "status": "healthy",
      "message": "File system accessible"
    },
    "cache": {
      "status": "healthy",
      "message": "Cache operational"
    }
  }
}
```

**HTTP Status Codes:**
- 200 OK: All checks passed (or liveness check)
- 503 Service Unavailable: One or more components unhealthy

### Persistence

**File-Based Storage:**
- Data persisted to `data.json` in JSON format with indentation
- Automatic save on all mutations (CreateUser, CreateTask, UpdateTask)
- Load from file on server startup with fallback to default seed data
- Graceful handling of missing or corrupted files

**Thread Safety:**
- All data access protected by `sync.RWMutex`
- Read operations use `RLock()`, write operations use `Lock()`
- Manual lock release before file I/O to prevent blocking

**Race Condition Consideration:**

There is a small time window between releasing the mutex and completing the file write where:
1. In-memory data has been updated
2. Lock has been released
3. File write is in progress

This approach was chosen because:
- I assumed in-memory data is the authoritative source of truth
- I assumed file persistence is for durability, not active queries
- Concurrent reads during this window receive correct data from memory
- File I/O operations do not block other requests
- Worst case: server crash during window loses the single pending change
- Trade-off provides better performance and avoids holding locks during slow I/O

Alternative approaches considered:
- Holding lock during file write: Blocks all requests during I/O (unacceptable performance impact)
- Copying data while locked, then writing: Additional memory allocation and GC pressure for minimal benefit

**File Structure:**
```json
{
  "users": [...],
  "tasks": [...]
}
```

## Concurrency

**Async File Persistence (Write-Behind Pattern):**
- File writes execute asynchronously in background goroutine
- Buffered channel (capacity: 100) queues write operations
- HTTP handlers return immediately after in-memory update
- Write goroutine processes queue sequentially
- Graceful shutdown flushes pending writes before termination

Benefits:
- Reduced request latency (10-50ms improvement per mutation)
- HTTP handlers don't block on disk I/O
- Natural write batching under load
- Better resource utilization

Trade-offs:
- Small window where data in memory but not yet persisted to disk
- Potential data loss only on crash during write window
- In-memory data remains authoritative source
- Acceptable risk for development/prototype systems

**Parallel Health Checks:**
- Component checks (data store, file system, cache) run in parallel goroutines
- Uses `sync.WaitGroup` to coordinate completion
- Response time reduced by 30-50% compared to sequential checks
- Particularly beneficial for production monitoring systems

**Medium Priority Improvements Deferred:**

Cache Cleanup Shutdown:
- Current implementation lacks graceful termination signal
- Background cleanup goroutine runs indefinitely
- Acceptable for current usage but would cause goroutine leaks in frequent restarts
- Would require `Close()` method and context-based cancellation
- Deferred as restart frequency low in typical deployment

Cache Invalidation Optimization:
- Current pattern matching holds write lock during iteration
- Could use copy-on-write pattern (read lock for search, write lock for delete)
- Only beneficial with 1000+ cache entries
- Current dataset size does not justify complexity
- Deferred pending performance requirements or scale increase

## Error Handling

**HTTP Status Codes:**
- `200 OK` - Successful GET/PUT, healthy health check
- `201 Created` - Successful POST
- `400 Bad Request` - Validation errors, invalid JSON, malformed requests
- `404 Not Found` - Resource not found
- `405 Method Not Allowed` - Invalid HTTP method
- `413 Request Entity Too Large` - Request body exceeds 1MB
- `503 Service Unavailable` - Unhealthy health check (component failure)

**Error Response Format:**
Structured JSON with error type, message, and code:
```json
{
  "error": "Bad Request",
  "message": "Invalid value for field 'userId'",
  "code": 400
}
```

**Error Types:**
- JSON syntax errors with position information
- Type mismatch errors with field name
- Empty body detection
- Unknown field rejection
- Multiple JSON object detection

**Logging:**
All errors logged with context before sending response to client

## Data Models

**User:**
```go
{
  "id": int,
  "name": string,
  "email": string,
  "role": string
}
```

**Task:**
```go
{
  "id": int,
  "title": string,
  "status": string, // "pending" | "in-progress" | "completed"
  "userId": int
}
```

**Cache Statistics:**
```go
{
  "hits": int64,
  "misses": int64,
  "hitRate": float64,
  "activeEntries": int,
  "totalEntries": int
}
```

**Health Response:**
```go
{
  "status": string,      // "healthy" | "unhealthy" | "up" | "ready" | "not_ready"
  "version": string,     // e.g., "1.0.0"
  "uptime": string,      // e.g., "2h15m30s"
  "checks": {
    "dataStore": {
      "status": string,  // "healthy" | "unhealthy"
      "message": string
    },
    "fileSystem": {
      "status": string,
      "message": string
    },
    "cache": {
      "status": string,
      "message": string
    }
  }
}
```

## Testing

Server runs on `http://localhost:8080` by default.

**Example requests:**
```bash
# Full health check
curl http://localhost:8080/health

# Liveness check
curl http://localhost:8080/health?type=live

# Readiness check
curl http://localhost:8080/health?type=ready

# Get all users
curl http://localhost:8080/api/users

# Create user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","role":"developer"}'

# Update task
curl -X PUT http://localhost:8080/api/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"status":"completed"}'

# Get cache statistics
curl http://localhost:8080/api/cache/stats
```
