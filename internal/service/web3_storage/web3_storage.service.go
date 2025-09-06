package web3_storage

import (
	"context"
	"ecom/internal/model"
	"mime/multipart"
)

type (
	IWeb3StorageService interface {
		UploadFile(ctx context.Context, tag string, fileHeader *multipart.FileHeader) (int, *model.UploadResponse, error)
		UploadFileBytes(ctx context.Context, tag string, fileBytes []byte, contentType string) (int, *model.UploadResponse, error)
		UploadFileBase64(ctx context.Context, tag string, base64 string) (int, *model.UploadResponse, error)
	}
)

var (
	localWeb3StorageService IWeb3StorageService
)

func InitWeb3StorageService(web3StorageService IWeb3StorageService) {
	localWeb3StorageService = web3StorageService
}

func Web3StorageService() IWeb3StorageService {
	if localWeb3StorageService == nil {
		panic("Web3StorageService not initialized")
	}
	return localWeb3StorageService
}
