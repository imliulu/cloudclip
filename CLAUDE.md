# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

CloudClip is a clipboard sharing application built with GoFrame framework. It allows users to create rooms and share clipboard content within those rooms across different devices. The application uses JWT for authentication and supports room-based clipboard sharing functionality.

## Architecture

The application follows GoFrame's MVC architecture pattern with the following key components:

- **API Layer** (`/api`): Contains API definitions using GoFrame's API generation tools, organized by modules (room, user) and versions (v1)
- **Controller Layer** (`/internal/controller`): Handles HTTP requests and responses, organized by modules (room, user)
- **Logic Layer** (`/internal/logic`): Contains business logic implementations, with room logic including in-memory storage for clips
- **DAO Layer** (`/internal/dao`): Data access objects for database operations
- **Model Layer** (`/internal/model`): Data models and entities
- **Middleware** (`/internal/middleware`): Authentication and CORS middleware
- **Constants** (`/internal/consts`): Application constants including JWT key

## Key Features

- User authentication with JWT tokens
- Room creation, deletion, and management
- Clipboard content sharing within rooms
- In-memory storage for clipboard content (with potential for database persistence)
- CORS support for web clients

## Development Commands

### Build Commands
```bash
# Build the binary
make build

# Install/Update GoFrame CLI tool
make cli

# Update GoFrame and its CLI to latest stable version
make up
```

### Generation Commands
```bash
# Generate controller and SDK from API definitions
make ctrl

# Generate DAO/DO/Entity files
make dao

# Generate enums files
make enums

# Generate Service files
make service

# Generate protobuf files
make pb

# Generate protobuf entities from database
make pbentity
```

### Docker Commands
```bash
# Build docker image
make image

# Build docker image and push to repository
make image.push
```

### Deployment Commands
```bash
# Deploy to kubernetes
make deploy
```

## Testing

The application doesn't currently have test files, but Go tests can be added following standard Go conventions with `_test.go` files. Run tests with:
```bash
go test ./...
```

## Linting

While there's no specific linter configuration in this project, you can use standard Go tools:
```bash
# Run go fmt
go fmt ./...

# Run go vet
go vet ./...

# Use golangci-lint if installed
golangci-lint run
```

## Important Notes

- The JWT key is hardcoded in `internal/consts/consts.go` - this should be changed to an environment variable in production
- Clipboard content is currently stored in memory only in the room logic, making it non-persistent across application restarts
- The application uses MySQL as configured in `hack/config.yaml` with connection string `mysql:root:123456@tcp(127.0.0.1:3306)/clip`
- API routes are structured with `/user` for user-related endpoints and `/room` for room-related endpoints
- Room-related endpoints require authentication via JWT tokens in the Authorization header