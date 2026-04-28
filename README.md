# Social Network

A Facebook-like social network built with Go (backend) and React (frontend), containerized with Docker.

## Features

- Authentication — register, login, logout with sessions/cookies
- Profiles — public/private, followers/following
- Posts — with image support (JPG, PNG, GIF) and privacy settings
- Groups — create, invite, join requests, posts, events
- Real-time chat — private and group messages via WebSocket
- Notifications — follow requests, group invitations, events

## Stack

- **Backend**: Go, SQLite, Gorilla WebSocket, bcrypt
- **Frontend**: React
- **Docker**: two containers (backend + frontend)

## Getting started

```bash
# Copy and fill in the environment file
cp .env.example .env

# Start both containers
docker compose -f docker/docker-compose.yml up --build
```

The app will be available at `http://localhost:<SERVER_PORT>`.

## Project structure

See [_docs/architecture.md](_docs/architecture.md) for the full project structure.

## Contributing

See [_docs/contributing.md](_docs/contributing.md) for branch strategy, commit conventions and code standards.
