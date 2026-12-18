.PHONY: dev dev-backend dev-frontend test

dev:
	@trap 'kill 0' EXIT; \
	$(MAKE) dev-backend & \
	$(MAKE) dev-frontend & \
	wait

dev-backend:
	air

dev-frontend:
	yarn --cwd web dev

test:
	go test -v ./...
