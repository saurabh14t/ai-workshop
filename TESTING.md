# Testing Guide

This document describes the testing setup for the AI Workshop application.

## Test Structure

### Unit Tests

Unit tests are located in the same package as the code they test:

- `backend/services/*_test.go` - Service layer unit tests
- `backend/handlers/*_test.go` - Handler layer unit tests

### Integration Tests

Integration tests are located in `backend/integration/integration_test.go` and test the integration between handlers and services with mocked dependencies.

## Running Tests

### Prerequisites

Install test dependencies:

```bash
cd backend
go get github.com/stretchr/testify/assert
go get github.com/stretchr/testify/mock
```

### Run All Tests

```bash
# From project root
make test

# Or manually
cd backend
go test ./...
```

### Run Unit Tests Only

```bash
make test-unit

# Or manually
cd backend
go test ./services/... ./handlers/...
```

### Run Integration Tests Only

```bash
make test-integration

# Or manually
cd backend
go test ./integration/...
```

### Run Tests with Coverage

```bash
cd backend
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Test Coverage

### Services Tests

- **AdminService**: Tests password validation, token generation, and token validation
- **AttendeeService**: Tests service initialization and struct validation
- **SpeakerService**: Tests service initialization and struct validation
- **SessionService**: Tests service initialization and struct validation

### Handler Tests

- **AdminHandler**: Tests login and token verification endpoints
- **AttendeeHandler**: Tests registration, count, get all, delete, and stats endpoints
- **SpeakerHandler**: Tests create, get all, get by ID, update, and delete endpoints
- **SessionHandler**: Tests create, get all, get by ID, update, and delete endpoints

### Integration Tests

- Admin login flow (login → verify token)
- Attendee registration flow
- Get attendee count
- Get speakers
- Get sessions

## Mocking

The tests use `testify/mock` for mocking dependencies:

- `MockFirestoreService`: Mocks Firestore operations
- `MockAttendeeService`: Mocks attendee service operations
- `MockSpeakerService`: Mocks speaker service operations
- `MockSessionService`: Mocks session service operations
- `MockAdminService`: Mocks admin service operations

## Test Data

Test data is created inline in test functions. For integration tests that require Firestore, you would typically:

1. Use Firestore Emulator for local testing
2. Use a test Firestore database
3. Mock Firestore operations (current approach)

## Continuous Integration

To run tests in CI/CD:

```yaml
# Example GitHub Actions workflow
- name: Run tests
  run: |
    cd backend
    go mod download
    go test -v ./...
```

## Troubleshooting

### Tests Fail with "package not found"

Run `go mod download` to download dependencies:

```bash
cd backend
go mod download
```

### Tests Fail with "undefined: assert"

Install testify:

```bash
cd backend
go get github.com/stretchr/testify/assert
go get github.com/stretchr/testify/mock
```

### Integration Tests Fail

Integration tests use mocked services. If they fail with Firestore errors, ensure:
1. Mock services are properly set up
2. No actual Firestore calls are being made
3. All dependencies are mocked

