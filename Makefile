.PHONY: test lint vet examples tidy clean

test:
	go test -race -count=1 github.com/handgemacht-ai/scenarigo/...

lint:
	golangci-lint run ./...

vet:
	go vet github.com/handgemacht-ai/scenarigo/...

examples:
	go test -v github.com/handgemacht-ai/scenarigo/examples/...

tidy:
	go mod tidy
	cd store/pgxstore && go mod tidy

clean:
	go clean -cache -testcache
