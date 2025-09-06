package httpclient

import (
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/utils"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type IWeb3StorageClient interface {
	UploadFile(uploadFileDto *model.UploadFileDto) (int, []model.UploadResponse, error)
	UploadJson(uploadJsonDto *model.UploadJsonDto) (int, []model.UploadResponse, error)
}

type web3StorageClient struct{}

func NewWeb3StorageClient() IWeb3StorageClient {
	return &web3StorageClient{}
}

func (h *web3StorageClient) UploadFile(uploadFileDto *model.UploadFileDto) (int, []model.UploadResponse, error) {
	url := fmt.Sprintf("%s/ipfs/pinata/upload", global.Config.Service.GatewayUrl)

	// Prepare the request body
	reqBody, err := json.Marshal(uploadFileDto)
	if err != nil {
		return http.StatusBadRequest, nil, err
	}

	// Fetch data from API
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": fmt.Sprintf("Basic %s", global.Config.Web3Storage.Token),
		"X-Group-ID":    global.Config.Web3Storage.GroupID,
	}

	codeResult, body, err := utils.Request("POST", url, reqBody, headers)
	if err != nil {
		var errResponse *model.UploadErrResponse
		if err := json.Unmarshal(body, &errResponse); err != nil {
			return http.StatusBadRequest, nil, err
		}
		return int(errResponse.StatusCode), nil, errors.New(errResponse.Message)
	}

	// Define a structure to parse the response
	var response []model.UploadResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return http.StatusBadRequest, nil, err
	}

	return codeResult, response, nil
}

func (h *web3StorageClient) UploadJson(uploadJsonDto *model.UploadJsonDto) (int, []model.UploadResponse, error) {
	url := fmt.Sprintf("%s/ipfs/pinata/json", global.Config.Service.GatewayUrl)

	// Prepare the request body
	reqBody, err := json.Marshal(uploadJsonDto)
	if err != nil {
		return http.StatusBadRequest, nil, err
	}

	// Fetch data from API
	headers := map[string]string{
		"Content-Type":  "application/json",
		"Authorization": fmt.Sprintf("Basic %s", global.Config.Web3Storage.Token),
		"X-Group-ID":    global.Config.Web3Storage.GroupID,
	}

	codeResult, body, err := utils.Request("POST", url, reqBody, headers)
	if err != nil {
		var errResponse *model.UploadErrResponse
		if err := json.Unmarshal(body, &errResponse); err != nil {
			return http.StatusBadRequest, nil, err
		}
		return int(errResponse.StatusCode), nil, errors.New(errResponse.Message)
	}

	// Define a structure to parse the response
	var response []model.UploadResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return http.StatusBadRequest, nil, err
	}

	return codeResult, response, nil
}
