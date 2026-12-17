.PHONY: dev dev-backend dev-frontend test

dev:
	@trap 'kill 0' EXIT; \
	$(MAKE) dev-backend & \
	$(MAKE) dev-frontend & \
	wait

dev-backend:
	air

dev-frontend:
	npm --prefix web run dev

test:
	go test -v ./...
