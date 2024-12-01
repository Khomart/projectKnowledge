# projectKnowledge

## Manually deploy from cli
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/confluence-parser/main.go && \
zip myFunction.zip bootstrap && \
aws lambda update-function-code --function-name myFunction --zip-file fileb://myFunction.zip