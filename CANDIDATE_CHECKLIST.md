# Candidate Checklist

Use this checklist to track your progress through the test.

## Phase 1: Setup (30 minutes)

- [x] Forked/cloned the repository
- [x] Installed Go 1.21+
- [x] Installed Node.js 16+
- [x] Installed dependencies (`npm install` in node-backend and react-frontend)
- [x] Started Go backend on port 8080
- [x] Started Node.js backend on port 3000
- [x] Started React frontend on port 5173
- [x] Verified application works end-to-end
- [x] Tested existing endpoints manually

## Phase 2: Core Requirements (2-3 hours)

### User Creation Endpoint
- [x] Added `POST /api/users` endpoint
- [x] Validates name, email, role fields
- [x] Validates email format
- [x] Generates unique ID
- [x] Returns 201 with created user
- [x] Returns 400 for invalid input
- [x] New users appear in GET `/api/users`

### Task Creation Endpoint
- [x] Added `POST /api/tasks` endpoint
- [x] Validates title, status, userId fields
- [x] Validates status enum (pending/in-progress/completed)
- [x] Validates userId exists
- [x] Generates unique ID
- [x] Returns 201 with created task
- [x] Returns 400 for invalid input
- [x] New tasks appear in GET `/api/tasks`

### Task Update Endpoint
- [x] Added `PUT /api/tasks/:id` endpoint
- [x] Supports partial updates
- [x] Validates status if provided
- [x] Validates userId if provided
- [x] Returns 200 with updated task
- [x] Returns 404 if task not found
- [x] Returns 400 for invalid input

### Request Logging
- [x] Added logging for all requests
- [x] Logs HTTP method
- [x] Logs request path
- [x] Logs response status code
- [x] Logs response time/duration
- [x] Logs errors with context
- [x] Logs are readable and consistent

## Phase 3: Advanced Requirements (Optional)

- [x] Data persistence (JSON file)
- [ ] Caching layer with expiration
- [ ] Request validation middleware
- [ ] Enhanced health check
- [ ] Other advanced features

## Phase 4: Code Quality

### Testing
- [ ] Unit tests for data store
- [ ] Integration tests for HTTP endpoints
- [ ] Test error cases
- [ ] Test edge cases
- [ ] Code coverage > 70%

### Code Organization
- [ ] Follows Go naming conventions
- [ ] Functions are focused and single-purpose
- [ ] Meaningful comments for complex logic
- [ ] No unused code

### Error Handling
- [ ] Proper error wrapping
- [ ] Appropriate HTTP status codes
- [ ] Meaningful error messages
- [ ] Errors logged with context
- [ ] Internal errors not exposed to clients

### Documentation
- [ ] GoDoc comments on exported functions
- [ ] API endpoint documentation
- [ ] Updated README
- [ ] Design decisions documented

## Phase 5: Bonus Tasks (Optional)

- [ ] Authentication/API keys
- [ ] Rate limiting
- [ ] Metrics/observability
- [ ] Database integration

## Submission

- [ ] All required features implemented
- [ ] Code compiles without errors
- [ ] All services run successfully
- [ ] Tests written and passing
- [ ] Documentation updated
- [ ] Code review notes (optional)

## Notes

Use this space to track any issues, questions, or design decisions:

```
[Your notes here]
```
