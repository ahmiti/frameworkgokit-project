package s3

import (
    "context"
    "io"
    "time"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/corg/frameworkgokit/storage"
)

type S3Storage struct {
    client *s3.Client
    bucket string
}

func init() {
    storage.Register("s3", New)
}

func New(ctx context.Context, dsn string) (storage.Storage, error) {
    bucket := dsn
    awsCfg, err := config.LoadDefaultConfig(ctx)
    if err != nil {
        return nil, err
    }
    client := s3.NewFromConfig(awsCfg)
    return &S3Storage{client: client, bucket: bucket}, nil
}

func (s *S3Storage) Put(ctx context.Context, key string, reader io.Reader, contentType string) error {
    _, err := s.client.PutObject(ctx, &s3.PutObjectInput{
        Bucket:      aws.String(s.bucket),
        Key:         aws.String(key),
        Body:        reader,
        ContentType: aws.String(contentType),
    })
    return err
}

func (s *S3Storage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
    result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(key),
    })
    if err != nil {
        return nil, err
    }
    return result.Body, nil
}

func (s *S3Storage) Stat(ctx context.Context, key string) (*storage.ObjectInfo, error) {
    result, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(key),
    })
    if err != nil {
        return nil, err
    }
    size := int64(0)
    if result.ContentLength != nil {
        size = *result.ContentLength
    }
    return &storage.ObjectInfo{
        Key:          key,
        Size:         size,
        ContentType:  aws.ToString(result.ContentType),
        ETag:         aws.ToString(result.ETag),
        LastModified: aws.ToTime(result.LastModified),
    }, nil
}

func (s *S3Storage) Delete(ctx context.Context, key string) error {
    _, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(key),
    })
    return err
}

func (s *S3Storage) SignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
    presigner := s3.NewPresignClient(s.client)
    req, err := presigner.PresignGetObject(ctx, &s3.GetObjectInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(key),
    }, func(opts *s3.PresignOptions) {
        opts.Expires = ttl
    })
    if err != nil {
        return "", err
    }
    return req.URL, nil
}

func (s *S3Storage) List(ctx context.Context, prefix string) ([]storage.ObjectInfo, error) {
    result, err := s.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
        Bucket: aws.String(s.bucket),
        Prefix: aws.String(prefix),
    })
    if err != nil {
        return nil, err
    }
    var objects []storage.ObjectInfo
    for _, obj := range result.Contents {
        size := int64(0)
        if obj.Size != nil {
            size = *obj.Size
        }
        objects = append(objects, storage.ObjectInfo{
            Key:          aws.ToString(obj.Key),
            Size:         size,
            LastModified: aws.ToTime(obj.LastModified),
            ETag:         aws.ToString(obj.ETag),
        })
    }
    return objects, nil
}

func (s *S3Storage) Close() error {
    return nil
}
