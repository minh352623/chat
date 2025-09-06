package impl

import (
	"context"
	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/service/web3_storage"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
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
func (w *web3StorageServiceImpl) UploadFile(ctx context.Context, tag string, fileHeader *multipart.FileHeader) (int, *model.UploadResponse, error) {
	// Open file
	fileContent, err := fileHeader.Open()
	if err != nil {
		return http.StatusBadRequest, nil, err
	}
	defer fileContent.Close()

	// Read bytes
	fileBytes, err := io.ReadAll(fileContent)
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	// Upload to Pinata
	codeResult, uploadResponse, err := w.UploadFileBytes(ctx, tag, fileBytes, fileHeader.Header.Get("Content-Type"))
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, uploadResponse, nil
}

// UploadFileBytes implements web3_storage.IWeb3StorageHandler.
func (w *web3StorageServiceImpl) UploadFileBytes(ctx context.Context, tag string, fileBytes []byte, contentType string) (int, *model.UploadResponse, error) {
	// Encode to base64
	base64Data := base64.StdEncoding.EncodeToString(fileBytes)
	base64String := fmt.Sprintf("data:%s;base64,%s", contentType, base64Data)

	// Upload to Pinata
	codeResult, uploadResponse, err := w.UploadFileBase64(ctx, tag, base64String)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, uploadResponse, nil
}

// UploadFileBase64 implements web3_storage.IWeb3StorageService.
func (w *web3StorageServiceImpl) UploadFileBase64(ctx context.Context, tag string, base64 string) (int, *model.UploadResponse, error) {
	// Prepare upload
	uploadFileData := model.UploadFileDto{
		Images: []model.ImageDto{
			{
				Key:    tag,
				Base64: base64,
			},
		},
		Tag: tag,
	}

	// Upload to Pinata
	codeResult, uploadResponse, err := w.web3StorageClient.UploadFile(&uploadFileData)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, &uploadResponse[0], nil
}
