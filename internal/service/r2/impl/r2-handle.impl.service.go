package impl

import (
	"bytes"
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/r2"
	"ecom/internal/service/r2/dtos"
	"ecom/internal/utils"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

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
	prefix string // {APP_ENV}/{APP_NAME}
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

	// Build prefix from APP_ENV and APP_NAME
	prefix := fmt.Sprintf("%s/%s", global.Config.Server.Mode, global.Config.Server.Name)

	return &r2ServiceImpl{
		client: client,
		bucket: global.Config.Service.R2.Bucket,
		public: global.Config.Service.R2.Public,
		prefix: prefix,
	}
}

// buildKey constructs the full key path: {prefix}/{tag}/{fileName}
func (r *r2ServiceImpl) buildKey(tag, fileName string) string {
	return fmt.Sprintf("%s/%s/%s", r.prefix, tag, fileName)
}

func (s *r2ServiceImpl) UploadFromURL(ctx context.Context, tag string, data []dtos.R2UploadFromURLDto) (int, []dtos.UploadResponse, error) {
	if len(data) == 0 {
		return 0, nil, nil
	}

	var (
		wg              sync.WaitGroup
		mu              sync.Mutex
		uploadResponses []dtos.UploadResponse
		firstError      error
	)
	errorCount := 0

	for _, dto := range data {
		if !utils.IsVideoURL(dto.URL) && !utils.IsImageURL(dto.URL) {
			errorCount++
			continue
		}

		wg.Add(1)
		go func(dto dtos.R2UploadFromURLDto) {
			defer wg.Done()

			resp, err := http.Get(dto.URL)
			if err != nil {
				mu.Lock()
				errorCount++
				if firstError == nil {
					firstError = fmt.Errorf("failed to download file from URL %s: %w", dto.URL, err)
				}
				mu.Unlock()
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				mu.Lock()
				errorCount++
				if firstError == nil {
					firstError = fmt.Errorf("unexpected status code %d for URL %s", resp.StatusCode, dto.URL)
				}
				mu.Unlock()
				return
			}

			fileBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				mu.Lock()
				errorCount++
				if firstError == nil {
					firstError = fmt.Errorf("failed to read response body from URL %s: %w", dto.URL, err)
				}
				mu.Unlock()
				return
			}

			contentType := resp.Header.Get("Content-Type")
			if contentType == "" {
				ext := strings.ToLower(filepath.Ext(dto.URL))
				if strings.Contains(ext, ".jpg") || strings.Contains(ext, ".jpeg") {
					contentType = "image/jpeg"
				} else if strings.Contains(ext, ".png") {
					contentType = "image/png"
				} else if strings.Contains(ext, ".gif") {
					contentType = "image/gif"
				} else if strings.Contains(ext, ".webp") {
					contentType = "image/webp"
				} else if strings.Contains(ext, ".mp4") {
					contentType = "video/mp4"
				} else if strings.Contains(ext, ".webm") {
					contentType = "video/webm"
				} else {
					contentType = "application/octet-stream"
				}
			}

			fileName := dto.Name
			if fileName == "" {
				fileName = uuid.New().String()
			}

			if contentType == "video/mp4" && !strings.HasSuffix(strings.ToLower(fileName), ".mp4") {
				fileName += ".mp4"
			} else if contentType == "video/webm" && !strings.HasSuffix(strings.ToLower(fileName), ".webm") {
				fileName += ".webm"
			} else if contentType == "image/jpeg" && !strings.HasSuffix(strings.ToLower(fileName), ".jpg") && !strings.HasSuffix(strings.ToLower(fileName), ".jpeg") {
				fileName += ".jpg"
			} else if contentType == "image/png" && !strings.HasSuffix(strings.ToLower(fileName), ".png") {
				fileName += ".png"
			} else if contentType == "image/gif" && !strings.HasSuffix(strings.ToLower(fileName), ".gif") {
				fileName += ".gif"
			} else if contentType == "image/webp" && !strings.HasSuffix(strings.ToLower(fileName), ".webp") {
				fileName += ".webp"
			}

			key := s.buildKey(tag, fileName)

			_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
				Bucket:      aws.String(s.bucket),
				Key:         aws.String(key),
				Body:        bytes.NewReader(fileBytes),
				ContentType: aws.String(contentType),
			})
			if err != nil {
				mu.Lock()
				errorCount++
				if firstError == nil {
					firstError = fmt.Errorf("failed to upload to R2 for URL %s: %w", dto.URL, err)
				}
				mu.Unlock()
				return
			}

			publicURL := fmt.Sprintf("%s/%s", s.public, key)

			response := dtos.UploadResponse{
				Id:       uuid.New().String(),
				Key:      key,
				Url:      publicURL,
				FileName: fileName,
			}

			mu.Lock()
			uploadResponses = append(uploadResponses, response)
			mu.Unlock()
		}(dto)
	}

	wg.Wait()

	if firstError != nil {
		return errorCount, uploadResponses, firstError
	}

	return 0, uploadResponses, nil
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
		keyName := item.Key
		if keyName == "" {
			keyName = uuid.New().String()
		}
		fullKey := r.buildKey(tag, keyName)

		_, err := r.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(r.bucket),
			Key:         aws.String(fullKey),
			Body:        bytes.NewReader(item.FileBytes),
			ContentType: aws.String(item.ContentType),
		})

		if err != nil {
			global.Logger.Error("Failed to upload to R2", zap.Error(err), zap.String("key", fullKey))
			return http.StatusInternalServerError, nil, err
		}

		responses = append(responses, dtos.UploadResponse{
			Id:       fullKey,
			Key:      keyName,
			Url:      fmt.Sprintf("%s/%s", r.public, fullKey),
			FileName: fullKey,
		})
	}

	return http.StatusOK, responses, nil
}

// UploadFileBase64 implements r2.IR2Service.
func (r *r2ServiceImpl) UploadFileBase64(ctx context.Context, tag string, dto []model.ImageDto) (int, []dtos.UploadResponse, error) {
	uploadFileBytesDto := make([]dtos.R2UploadFileBytesDto, 0, len(dto))
	for _, item := range dto {
		// Logs URI format: data:<contentType>;base64,<data>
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
