run: 
	go run cmd/api/main.go

seed:
	go run cmd/api/main.go -seed

mock:
	@mkdir -p shared/mock
	@rm -rf shared/mock/*

	@echo "mock contract"
	@mockgen --source=./internal/contract/repository/repository.go -destination=./shared/mock/contract/repository/repository.go --package=mock_contract
	@mockgen --source=./internal/contract/service/service.go -destination=./shared/mock/contract/service/service.go --package=mock_contract

	@echo "mock repositories"
	@mockgen --source=./internal/repository/interfaces/user.go -destination=./shared/mock/repository/user.go --package=mock_repository

test:
	@mkdir -p shared/coverage
	@rm -f shared/coverage/cover.out
	@{ \
		arch=$$(go env GOARCH); \
		if [ "$$arch" = "arm64" ]; then \
			echo "Detected GOARCH=arm64, running tests with GOARCH=amd64"; \
			GOARCH=amd64 GOTOOLCHAIN=go1.25.1 go test -v -cover -coverpkg=./internal/adapter/...,./internal/core/... -coverprofile=./shared/coverage/cover.out ./...; \
		else \
			GOTOOLCHAIN=go1.25.1 go test -v -cover -coverpkg=./internal/adapter/...,./internal/core/... -coverprofile=./shared/coverage/cover.out ./...; \
		fi; \
	}

coverage:
	@go tool cover -func=./shared/coverage/cover.out
	@go tool cover -html=./shared/coverage/cover.out  -o ./shared/coverage/cover.html