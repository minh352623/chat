package model

import (
	"encoding/json"
)

type ImageDto struct {
	Key    string `json:"key"`
	Base64 string `json:"base64"`
}

type UploadFileDto struct {
	Images []ImageDto `json:"images"`
	Tag    string     `json:"tag"`
}

type UploadResponse struct {
	Id       string `json:"id"`
	Key      string `json:"key"`
	Cid      string `json:"cid"`
	Url      string `json:"url"`
	Folder   string `json:"folder"`
	FileName string `json:"fileName"`
}

type UploadJsonDto struct {
	Data json.RawMessage `json:"data"`
}
