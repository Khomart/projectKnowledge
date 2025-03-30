# projectKnowledge

## Manually create a new function from CLI

GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/knowledge-builder/main.go && \
zip myFunction.zip bootstrap && \
aws lambda create-function --function-name processDataLambda \
--runtime provided.al2023 --handler bootstrap \
--architectures arm64 \
--role arn:aws:iam::135234974038:role/processing-data-lambdas \
--zip-file fileb://myFunction.zip

## Manually deploy update from cli
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/knowledge-builder/main.go && \
zip myFunction.zip bootstrap && \
aws lambda update-function-code --function-name processDataLambda --zip-file fileb://myFunction.zip