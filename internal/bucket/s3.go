package bucket

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type BucketModelInterface interface {
	UploadFile(ctx context.Context, bucketName string, key string, contentType string, file multipart.File) error
}

type BucketModel struct {
	S3Client *s3.Client
}

func (b *BucketModel) UploadFile(ctx context.Context, bucketName string, key string, contentType string, file multipart.File) error {
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	if _, err = b.S3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(key),
		Body:        bytes.NewReader(fileBytes),
		ContentType: aws.String(contentType),
		ACL:         types.ObjectCannedACLPublicRead,
	}); err != nil {
		return err
	}
	return nil
}
