package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/wungjyan/mblog/server/config"
)

type s3Storage struct {
	client    *s3.Client
	bucket    string
	publicURL string // 公开访问 URL 前缀，末尾不带 /
}

func newS3Storage(cfg *config.Config) (Storage, error) {
	if cfg.S3Bucket == "" {
		return nil, fmt.Errorf("S3_BUCKET is required for s3 storage")
	}
	if cfg.S3AccessKeyID == "" || cfg.S3SecretAccessKey == "" {
		return nil, fmt.Errorf("S3_ACCESS_KEY_ID and S3_SECRET_ACCESS_KEY are required for s3 storage")
	}

	creds := credentials.NewStaticCredentialsProvider(cfg.S3AccessKeyID, cfg.S3SecretAccessKey, "")

	awsCfg := aws.Config{
		Region:      cfg.S3Region,
		Credentials: creds,
	}

	opts := []func(*s3.Options){
		func(o *s3.Options) {
			if cfg.S3Endpoint != "" {
				o.BaseEndpoint = aws.String(cfg.S3Endpoint)
				// R2 / MinIO 等自定义 endpoint 需要 path-style
				o.UsePathStyle = true
			}
		},
	}

	client := s3.NewFromConfig(awsCfg, opts...)

	publicURL := strings.TrimRight(cfg.S3PublicURL, "/")
	if publicURL == "" {
		// 回退：从 endpoint + bucket 拼接
		if cfg.S3Endpoint != "" {
			u, err := url.Parse(cfg.S3Endpoint)
			if err == nil {
				publicURL = fmt.Sprintf("%s://%s/%s", u.Scheme, u.Host, cfg.S3Bucket)
			}
		}
	}

	return &s3Storage{
		client:    client,
		bucket:    cfg.S3Bucket,
		publicURL: publicURL,
	}, nil
}

func (s *s3Storage) Upload(ctx context.Context, key string, r io.Reader, contentType string) (string, error) {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        r,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("s3 put object: %w", err)
	}

	return s.publicURL + "/" + key, nil
}
