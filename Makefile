# -------------------------
# Config
# -------------------------
APP_NAME := myapp
FRONTEND_DIR := frontend
GO_MAIN := cmd/server/main.go
AIR := $(shell go env GOPATH)/bin/air

# -------------------------
# Helpers
# -------------------------
.PHONY: dev prod build-frontend clean

# -------------------------
# Dev (HMR)
# -------------------------
dev:
	@echo "🚀 Starting DEV mode (Air + Vite HMR)"
	cd $(FRONTEND_DIR) && pnpm install
	cd $(FRONTEND_DIR) && pnpm run dev & \
	APP_ENV=dev $(AIR)

# -------------------------
# Build frontend (Prod)
# -------------------------
build-frontend:
	@echo "📦 Building frontend (Vite prod build)"
	cd $(FRONTEND_DIR) && pnpm install
	cd $(FRONTEND_DIR) && pnpm run build

# -------------------------
# Prod
# -------------------------
prod: build-frontend
	@echo "🚀 Starting PROD mode"
	APP_ENV=prod go run $(GO_MAIN)

# -------------------------
# Clean
# -------------------------
clean:
	@echo "🧹 Cleaning frontend build artifacts"
	rm -rf $(FRONTEND_DIR)/dist
