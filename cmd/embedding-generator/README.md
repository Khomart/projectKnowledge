# Embedding Generator Lambda

This Lambda function processes content from Confluence and generates embeddings for semantic search. It is triggered by messages in the Confluence queue and sends the generated embedding IDs to a separate queue for further processing.

## Function Behavior

1. **Trigger**: SQS event from Confluence queue
2. **Input**: Messages containing:
   - Confluence page content
   - Page metadata
   - Source type
   - Unique ID
3. **Output**: Sends messages to SQS queue containing:
   - Generated embedding IDs
   - Original content ID
   - Source type
   - Metadata

## Environment Variables

- `EMBEDDING_QUEUE_URL`: URL of the queue to send embedding IDs to
- `OPENSEARCH_DOMAIN`: OpenSearch domain endpoint for storing embeddings

## IAM Permissions

- `sqs:ReceiveMessage`, `sqs:DeleteMessage`, `sqs:GetQueueAttributes`: To read from Confluence queue
- `sqs:SendMessage`: To send messages to the embedding queue
- `logs:CreateLogGroup`, `logs:CreateLogStream`, `logs:PutLogEvents`: For logging

## Manual Deployment Instructions

### Create a new function
```bash
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/embedding-generator/main.go && \
zip myFunction.zip bootstrap && \
aws lambda create-function --function-name myFunction \
--runtime provided.al2023 --handler bootstrap \
--architectures arm64 \
--role arn:aws:iam::135234974038:role/processing-data-lambdas \
--zip-file fileb://myFunction.zip
```

### Update existing function
```bash
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/embedding-generator/main.go && \
zip myFunction.zip bootstrap && \
aws lambda update-function-code --function-name myFunction --zip-file fileb://myFunction.zip
```