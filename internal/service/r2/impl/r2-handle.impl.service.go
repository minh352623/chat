package impl

import (
	"bytes"
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/r2"
	"ecom/internal/service/r2/dtos"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type r2ServiceImpl struct {
	client *s3.Client
	bucket string
	public string
}

func NewR2Service() r2.IR2Service {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion("auto"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			global.Config.Service.R2.AccessKeyId,
			global.Config.Service.R2.SecretAccessKey,
			"",
		)),
	)
	if err != nil {
		global.Logger.Fatal("Failed to load R2 config", zap.Error(err))
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(global.Config.Service.R2.Url)
	})

	return &r2ServiceImpl{
		client: client,
		bucket: global.Config.Service.R2.Bucket,
		public: global.Config.Service.R2.Public,
	}
}

// UploadFileHeader implements r2.IR2Service.
func (r *r2ServiceImpl) UploadFileHeader(ctx context.Context, tag string, dto []dtos.R2UploadFileDto) (int, []dtos.UploadResponse, error) {
	uploadFileBytesDto := make([]dtos.R2UploadFileBytesDto, 0, len(dto))
	for _, item := range dto {
		fileContent, err := item.FileHeader.Open()
		if err != nil {
			return http.StatusBadRequest, nil, err
		}
		defer fileContent.Close()

		fileBytes, err := io.ReadAll(fileContent)
		if err != nil {
			return http.StatusInternalServerError, nil, err
		}

		uploadFileBytesDto = append(uploadFileBytesDto, dtos.R2UploadFileBytesDto{
			Key:         item.Key,
			FileBytes:   fileBytes,
			ContentType: item.FileHeader.Header.Get("Content-Type"),
		})
	}

	return r.UploadFileBytes(ctx, tag, uploadFileBytesDto)
}

// UploadFileBytes implements r2.IR2Service.
func (r *r2ServiceImpl) UploadFileBytes(ctx context.Context, tag string, dto []dtos.R2UploadFileBytesDto) (int, []dtos.UploadResponse, error) {
	responses := make([]dtos.UploadResponse, 0, len(dto))

	for _, item := range dto {
		fileName := fmt.Sprintf("%s/%s", tag, item.Key)
		if item.Key == "" {
			fileName = fmt.Sprintf("%s/%s", tag, uuid.New().String())
		}

		_, err := r.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(r.bucket),
			Key:         aws.String(fileName),
			Body:        bytes.NewReader(item.FileBytes),
			ContentType: aws.String(item.ContentType),
		})

		if err != nil {
			global.Logger.Error("Failed to upload to R2", zap.Error(err), zap.String("fileName", fileName))
			return http.StatusInternalServerError, nil, err
		}

		responses = append(responses, dtos.UploadResponse{
			Id:       fileName,
			Key:      item.Key,
			Url:      fmt.Sprintf("%s/%s", r.public, fileName),
			FileName: fileName,
		})
	}

	return http.StatusOK, responses, nil
}

// UploadFileBase64 implements r2.IR2Service.
func (r *r2ServiceImpl) UploadFileBase64(ctx context.Context, tag string, dto []model.ImageDto) (int, []dtos.UploadResponse, error) {
	uploadFileBytesDto := make([]dtos.R2UploadFileBytesDto, 0, len(dto))
	for _, item := range dto {
		// Data URI format: data:<contentType>;base64,<data>
		parts := strings.Split(item.Base64, ",")
		if len(parts) != 2 {
			return http.StatusBadRequest, nil, fmt.Errorf("invalid base64 format")
		}

		header := parts[0]
		data := parts[1]

		contentType := "application/octet-stream"
		if strings.HasPrefix(header, "data:") && strings.Contains(header, ";base64") {
			contentType = header[5:strings.Index(header, ";base64")]
		}

		fileBytes, err := base64.StdEncoding.DecodeString(data)
		if err != nil {
			return http.StatusBadRequest, nil, err
		}

		uploadFileBytesDto = append(uploadFileBytesDto, dtos.R2UploadFileBytesDto{
			Key:         item.Key,
			FileBytes:   fileBytes,
			ContentType: contentType,
		})
	}

	return r.UploadFileBytes(ctx, tag, uploadFileBytesDto)
}
