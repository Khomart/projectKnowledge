package awsimplementation

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

type SQSClient struct {
	sqsClient *sqs.Client
	queueURL  string
}

func NewSQSClient(cfg aws.Config, queueURL string) *SQSClient {
	return &SQSClient{
		sqsClient: sqs.NewFromConfig(cfg),
		queueURL:  queueURL,
	}
}

func (s *SQSClient) SendMessage(ctx context.Context, message string) error {
	_, err := s.sqsClient.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(s.queueURL),
		MessageBody: aws.String(message),
	})
	return err
}
