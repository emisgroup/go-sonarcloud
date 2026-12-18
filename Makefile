gen:
	go run gen/*.go
	gofmt -w gen sonarcloud

.PHONY: gen
