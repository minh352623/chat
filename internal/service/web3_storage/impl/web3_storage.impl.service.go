package impl

import (
	"context"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/service/web3_storage"
	"ecom/internal/service/web3_storage/types"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
)

type web3StorageServiceImpl struct {
	web3StorageClient httpclient.IWeb3StorageClient
}

func NewWeb3StorageServiceImpl(
	web3StorageClient httpclient.IWeb3StorageClient,
) web3_storage.IWeb3StorageService {
	return &web3StorageServiceImpl{
		web3StorageClient: web3StorageClient,
	}
}

// UploadFile implements web3storage.IWeb3StorageHandler.
func (w *web3StorageServiceImpl) UploadFile(ctx context.Context, tag string, dto []types.Web3StorageUploadFileDto) (int, []model.UploadResponse, error) {
	uploadFileBytesDto := make([]types.Web3StorageUploadFileBytesDto, 0, len(dto))
	for _, item := range dto {
		// Open file
		fileContent, err := item.FileHeader.Open()
		if err != nil {
			return http.StatusBadRequest, nil, err
		}
		defer fileContent.Close()

		// Read bytes
		fileBytes, err := io.ReadAll(fileContent)
		if err != nil {
			return http.StatusInternalServerError, nil, err
		}

		uploadFileBytesDto = append(uploadFileBytesDto, types.Web3StorageUploadFileBytesDto{
			Key:         item.Key,
			FileBytes:   fileBytes,
			ContentType: item.FileHeader.Header.Get("Content-Type"),
		})
	}

	// Upload to Pinata
	codeResult, uploadResponse, err := w.UploadFileBytes(ctx, tag, uploadFileBytesDto)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, uploadResponse, nil
}

// UploadFileBytes implements web3_storage.IWeb3StorageHandler.
func (w *web3StorageServiceImpl) UploadFileBytes(ctx context.Context, tag string, dto []types.Web3StorageUploadFileBytesDto) (int, []model.UploadResponse, error) {
	imageDto := make([]model.ImageDto, 0, len(dto))
	for _, item := range dto {
		// Encode to base64
		base64Data := base64.StdEncoding.EncodeToString(item.FileBytes)
		base64String := fmt.Sprintf("data:%s;base64,%s", item.ContentType, base64Data)
		imageDto = append(imageDto, model.ImageDto{
			Key:    item.Key,
			Base64: base64String,
		})
	}

	// Upload to Pinata
	codeResult, uploadResponse, err := w.UploadFileBase64(ctx, tag, imageDto)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, uploadResponse, nil
}

// UploadFileBase64 implements web3_storage.IWeb3StorageService.
func (w *web3StorageServiceImpl) UploadFileBase64(ctx context.Context, tag string, dto []model.ImageDto) (int, []model.UploadResponse, error) {
	// Prepare upload
	uploadFileData := model.UploadFileDto{
		Images: dto,
		Tag:    tag,
	}

	// Upload to Pinata
	codeResult, uploadResponse, err := w.web3StorageClient.UploadFile(&uploadFileData)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, uploadResponse, nil
}
