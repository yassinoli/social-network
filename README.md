SOCIAL NETWORK PROJECT

A Facebook-like social networking platform built with a JavaScript frontend and a Go backend.

FEATURES
- Authentication with sessions and cookies
- Public and private profiles
- Follow/unfollow system
- Posts and comments with images/GIFs
- Group creation and management
- Group events
- Real-time private and group chats using WebSockets
- Notifications system

TECH STACK
Frontend:
- Next.js / Vue.js / Svelte / other JS framework

Backend:
- Go (Golang)

Database:
- SQLite

Other:
- Docker
- WebSockets
- bcrypt
- UUID
- SQL migrations

PROJECT STRUCTURE

backend/
 ├── pkg/
 │   ├── db/
 │   │   ├── migrations/
 │   │   └── sqlite/
 │   └── ...
 └── server.go

frontend/
 └── ...

SETUP

Backend:
1. cd backend
2. go mod tidy
3. go run server.go

Frontend:
1. cd frontend
2. npm install
3. npm run dev

DOCKER

Build:
docker-compose build

Run:
docker-compose up

Stop:
docker-compose down

LEARNING OBJECTIVES
- Full-stack development
- Authentication
- SQL and migrations
- Docker containerization
- Real-time communication with WebSockets
- Frontend/backend integration