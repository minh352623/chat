package types

import "mime/multipart"

type Web3StorageUploadFileDto struct {
	Key        string
	FileHeader *multipart.FileHeader
}

type Web3StorageUploadFileBytesDto struct {
	Key         string
	FileBytes   []byte
	ContentType string
}
