.PHONY: build

build-ConfluenceParser:
	GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/confluence-parser/main.go
	cp ./bootstrap $(ARTIFACTS_DIR)/bootstrap 