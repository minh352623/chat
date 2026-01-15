package dtos

import (
	"ecom/internal/model"
	"mime/multipart"
)

type UploadFileDto struct {
	Images []model.ImageDto `json:"images"`
	Tag    string           `json:"tag"`
}

type UploadResponse struct {
	Id       string `json:"id"`
	Key      string `json:"key"`
	Url      string `json:"url"`
	FileName string `json:"fileName"`
}

type R2UploadFileDto struct {
	Key        string
	FileHeader *multipart.FileHeader
}

type R2UploadFileBytesDto struct {
	Key         string
	FileBytes   []byte
	ContentType string
}
