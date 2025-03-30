# projectKnowledge

## Manually create a new function from CLI

GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/confluence-parser/main.go && \
zip myFunction.zip bootstrap && \
aws lambda create-function --function-name myFunction \
--runtime provided.al2023 --handler bootstrap \
--architectures arm64 \
--role arn:aws:iam::135234974038:role/processing-data-lambdas \
--zip-file fileb://myFunction.zip

## Manually deploy update from cli
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/confluence-parser/main.go && \
zip myFunction.zip bootstrap && \
aws lambda update-function-code --function-name myFunction --zip-file fileb://myFunction.zip