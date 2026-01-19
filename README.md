# flowGopher


## Purpose

This project is primarily for learning Go (Golang) and exploring GitLab workflows, pipelines, and the GitLab API. It serves as a hands-on exercise to deepen understanding of backend development, authentication, and CI/CD automation using modern Go practices and GitLab integration.

flowGopher is a Go-based backend service for managing GitLab webhooks, authentication, and CI/CD pipeline operations. It provides a RESTful API for user authentication via GitLab OAuth, project and pipeline management, and webhook subscription handling.

## Features

- **GitLab OAuth Authentication**: Secure login and token management using GitLab OAuth2.
- **Webhook Management**: Subscribe/unsubscribe to GitLab project webhooks and process events.
- **Pipeline Operations**: Trigger, rerun, cancel, and delete GitLab pipelines via API.
- **User & Project Management**: List user projects, manage subscriptions, and retrieve user info.
- **JWT-based Auth**: Secure API endpoints with JWT tokens.
- **Database Support**: Works with PostgreSQL or SQLite for user and subscription data.

## Project Structure

- `cmd/server/main.go` — Application entrypoint and server setup.
- `internal/auth/` — GitLab OAuth handlers and token logic.
- `internal/database/` — Database models and initialization.
- `internal/handlers/` — HTTP endpoint handlers for API and webhooks.
- `internal/routes/` — API route definitions using chi router.
- `internal/middleware/` — Authentication middleware.
- `internal/gitlabTools/` — GitLab API client and helpers.
- `internal/tools/` — JWT utilities and environment loading.
- `internal/types/` — Shared type definitions.

## Getting Started

### Prerequisites

- Go 1.24+
- PostgreSQL or SQLite database
- GitLab OAuth application credentials

### Setup

1. Clone the repository and set required environment variables:
	- `BASEURL`, `GITLAB_CLIENT_ID`, `GITLAB_CLIENT_SECRET`, `DB_TYPE`, `DB_URL`, `JWT_SECRET`, `JWT_EXPIRY_MINS`
2. Build and run the server:
	```sh
	make build
	./bin/flow
	```
	Or run directly:
	```sh
	make run
	```

### API Overview

- **/auth/gitlab** — Start GitLab OAuth login
- **/auth/gitlab/callback** — OAuth callback
- **/auth/refresh** — Refresh JWT token
- **/webhooks/gitlab** — Receive GitLab webhook events
- **/api/projects** — List user projects
- **/api/subscribe/{projectID}** — Subscribe to project webhooks
- **/api/unsubscribe/{projectID}** — Unsubscribe from project webhooks
- **/api/pipelines/** — Pipeline operations (run, rerun, cancel, delete)
- **/api/me** — Get current user info

## Development

- Run tests:
  ```sh
  make test
  ```
