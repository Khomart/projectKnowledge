# projectKnowledge

## Prerequisites

1. AWS SAM CLI installed
2. AWS CLI configured with appropriate credentials
3. Atlassian API credentials

## Setup

1. Create the secret in AWS Secrets Manager:
```bash
aws secretsmanager create-secret \
    --name project-knowledge-atlassian-credentials \
    --secret-string '{"email":"your-email@example.com","api_token":"your-api-token","atlassian_domain":"your-domain"}'
```

## Deployment

### Using AWS SAM (Recommended)

1. Build the application:
```bash
sam build
```

2. Deploy the stack:
```bash
sam deploy --guided
```

This will walk you through the deployment process and ask for:
- Stack name (default: project-knowledge)
- AWS Region
- Confirmation of IAM role creation
- Any parameter values

3. For subsequent deployments, you can use:
```bash
sam deploy
```

### Manual Lambda Deployment (Legacy)

If you need to deploy manually using AWS CLI:

```bash
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/confluence-parser/main.go && \
zip myFunction.zip bootstrap && \
aws lambda create-function --function-name myFunction \
--runtime provided.al2023 --handler bootstrap \
--architectures arm64 \
--role arn:aws:iam::135234974038:role/processing-data-lambdas \
--zip-file fileb://myFunction.zip
```

To update an existing function:
```bash
GOOS=linux GOARCH=arm64 go build -tags lambda.norpc -o bootstrap cmd/confluence-parser/main.go && \
zip myFunction.zip bootstrap && \
aws lambda update-function-code --function-name myFunction --zip-file fileb://myFunction.zip
```

## Local Testing

You can test the function locally using SAM:
```bash
sam local invoke ConfluenceParser
```

## Resources Created

The SAM template creates the following resources:
- Lambda function for Confluence parsing
- IAM role with necessary permissions
- SQS queue for message processing
- Dead Letter Queue (DLQ) for failed messages
- CloudWatch Events rule for scheduling