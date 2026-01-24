package r2

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/r2/dtos"
)

type (
	IR2Service interface {
		UploadFileHeader(ctx context.Context, tag string, dto []dtos.R2UploadFileDto) (int, []dtos.UploadResponse, error)
		UploadFileBytes(ctx context.Context, tag string, dto []dtos.R2UploadFileBytesDto) (int, []dtos.UploadResponse, error)
		UploadFileBase64(ctx context.Context, tag string, dto []model.ImageDto) (int, []dtos.UploadResponse, error)
		UploadFromURL(ctx context.Context, tag string, dtos []dtos.R2UploadFromURLDto) (int, []dtos.UploadResponse, error)
	}
)

var (
	localR2Service IR2Service
)

func InitR2Service(r2Service IR2Service) {
	localR2Service = r2Service
}

func R2Service() IR2Service {
	if localR2Service == nil {
		panic("R2Service not initialized")
	}
	return localR2Service
}
