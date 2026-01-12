package middlewares

import (
	"context"
	"ecom/global"
	"ecom/internal/utils"
	"ecom/internal/utils/auth"
	"ecom/internal/vo"
	"ecom/pkg/response"
	"encoding/json"
	"errors"
	"fmt"

	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func JwtAuthMiddleware(isTokenRequireds ...bool) gin.HandlerFunc {

	return func(c *gin.Context) {
		isTokenRequired := true
		if len(isTokenRequireds) > 0 {
			isTokenRequired = isTokenRequireds[0]
		}

		start := time.Now()

		jwtToken := auth.ExtractBearerToken(c)

		if jwtToken == "" && isTokenRequired {
			response.ErrorResponse(c, http.StatusUnauthorized, "Token not found")
			c.Abort()
			return
		}

		cacheKey := fmt.Sprintf("ctu_order_%s", jwtToken)

		validationReq := &vo.TokenValidationRequest{
			ClientID: global.Config.Sso.ClientID,
			Token:    jwtToken,
		}

		var validationResp vo.TokenValidationResponse

		if jwtToken != "" {
			if resultBytes, err := global.Rdb.Get(context.Background(), cacheKey).Bytes(); err == nil {
				data := vo.TokenValidationResponse{}
				if err := json.Unmarshal(resultBytes, &data); err == nil {
					validationResp = data
				}
			} else {
				codeResult, validationResponse, err := TokenVerification(validationReq)
				if err != nil {
					global.Logger.Error("Token verification failed", zap.Error(err))
					msg := err.Error()
					if msg == "token stale" {
						msg = "token_terminated"
					}
					response.ErrorResponse(c, codeResult, msg)
					c.Abort()
					return
				}
				validationResp = *validationResponse
			}

			go func() {
				if resultBytes, err := json.Marshal(validationResp); err == nil {
					err = global.Rdb.Set(context.Background(), cacheKey, resultBytes, time.Minute*2).Err()
					if err != nil {
						global.Logger.Error("Set cache error", zap.Error(err))
					}
				}
			}()
			// Store user in context
		}
		c.Set("user_id", validationResp.Result.Sub.String())
		c.Set("payload", validationResp.Result)
		fmt.Println("Validate token success", time.Since(start))

		c.Next()
	}
}

func TokenVerification(req *vo.TokenValidationRequest) (int, *vo.TokenValidationResponse, error) {
	url := fmt.Sprintf("%s/token/validate", global.Config.Service.GatewayUrl)

	reqBody, err := json.Marshal(req)
	if err != nil {
		return http.StatusBadRequest, nil, err
	}

	headers := map[string]string{
		"Content-Type": "application/json",
		"X-Api-Key":    global.Config.Sso.ApiKey,
	}
	codeResult, body, requestErr := utils.Request("POST", url, reqBody, headers)

	var response *vo.SsoResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		return http.StatusBadRequest, nil, err
	}

	if requestErr != nil {
		global.Logger.Error("Token verification failed", zap.Error(requestErr))
		return codeResult, nil, errors.New(response.Message)
	}

	var data *vo.TokenValidationResponse
	if err = json.Unmarshal(response.Data, &data); err != nil {
		return http.StatusBadRequest, nil, fmt.Errorf("failed to parse response data: %w", err)
	}

	return codeResult, data, nil
}
