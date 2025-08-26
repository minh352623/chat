package vo

import (
	"ecom/internal/model"
	"encoding/json"
)

type TokenValidationRequest struct {
	ClientID string `json:"client_id"`
	Token    string `json:"token"`
}
type SsoResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Success bool            `json:"success"`
}
type TokenValidationResponse struct {
	Message string             `json:"message"`
	Result  model.JwtPayloadKc `json:"result"`
}
