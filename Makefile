.PHONY: backend frontend build test

backend:
	cd backend && go run ./api/cmd

frontend:
	cd frontend && npm run dev

build:
	cd backend && go build ./...
	cd frontend && npm run build

test:
	cd backend && go test ./...
	cd frontend && npm run typecheck
