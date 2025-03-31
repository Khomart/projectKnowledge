# Confluence Parser Lambda

This Lambda function is responsible for fetching and processing content from Confluence. It runs on a schedule every 8 hours to keep the knowledge base up to date.

## Function Behavior

1. **Schedule**: Runs every 8 hours via EventBridge
2. **Input**: None (triggered by schedule)
3. **Output**: Sends messages to SQS queue containing:
   - Confluence page content
   - Page metadata (ID, title, etc.)
   - Source type (Confluence)
   - Unique ID for tracking

## Environment Variables

- `ATLASSIAN_DOMAIN`: Your Atlassian domain
- `SQS_QUEUE_URL`: URL of the queue to send messages to
- `SECRET_NAME`: Name of the AWS Secrets Manager secret containing Atlassian credentials

## IAM Permissions

- `secretsmanager:GetSecretValue`: To retrieve Atlassian credentials
- `sqs:SendMessage`: To send messages to the queue
- `logs:CreateLogGroup`, `logs:CreateLogStream`, `logs:PutLogEvents`: For logging

## Manual Deployment Instructions

### Create a new function
```bash
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/confluence-parser/main.go && \
zip myFunction.zip bootstrap && \
aws lambda create-function --function-name myFunction \
--runtime provided.al2023 --handler bootstrap \
--architectures arm64 \
--role arn:aws:iam::135234974038:role/processing-data-lambdas \
--zip-file fileb://myFunction.zip
```

### Update existing function
```bash
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/confluence-parser/main.go && \
zip myFunction.zip bootstrap && \
aws lambda update-function-code --function-name myFunction --zip-file fileb://myFunction.zip
```