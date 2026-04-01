# PROST-QS Folder Map

## Core folders
- `prostqs-kernel-backend`: API Kernel (Go, auth, identity, billing, policy, telemetry)
- `prostqs-control-frontend`: Console Web (Next.js, dashboard, admin, auth)

## Legacy naming (for reference)
- old `backend` -> `prostqs-kernel-backend`
- old `frontend` -> `prostqs-control-frontend`

## Local run
- Backend: `cd prostqs-kernel-backend && go run ./cmd/api/...`
- Frontend: `cd prostqs-control-frontend && npm run dev`

## Docker run
- Root: `docker-compose up --build`
- Backend only: `docker-compose up --build prostqs-kernel-backend`
- Frontend + backend: `docker-compose up --build prostqs-kernel-backend prostqs-control-frontend`
