package httpclient

import (
	"bytes"
	"context"
	"crypto/md5"
	"ecom/internal/utils"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ecom/global"
	"ecom/internal/model"
	redisService "ecom/internal/service/redis"
)

type PeerTubeClient struct {
	baseURL     string
	username    string
	password    string
	httpClient  *http.Client
	redisClient redisService.IRedisService
}

func NewPeerTubeClient() *PeerTubeClient {
	return &PeerTubeClient{
		baseURL:     global.Config.PeerTube.BaseURL,
		username:    global.Config.PeerTube.Username,
		password:    global.Config.PeerTube.Password,
		httpClient:  &http.Client{Timeout: 0},
		redisClient: redisService.RedisService(),
	}
}

func (pc *PeerTubeClient) NotifyVideoView(ctx context.Context, videoID string, currentTime int64, token string, sessionId string) error {
	endpoint := fmt.Sprintf("/api/v1/videos/%s/views", videoID)
	fmt.Println("Notify video view", videoID, currentTime, sessionId)

	req, err := pc.NewRequest("PUT", endpoint, map[string]interface{}{"currentTime": currentTime})
	if err != nil {
		return fmt.Errorf("failed to create view notification request: %w", err)
	}

	if token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to send view notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (pc *PeerTubeClient) RatingVideo(ctx context.Context, videoID string, isLike bool, token string) error {
	rateReq := map[string]interface{}{
		"rating": "dislike",
	}
	if isLike {
		rateReq["rating"] = "like"
	}
	endpoint := fmt.Sprintf("/api/v1/videos/%s/rate", videoID)
	req, err := pc.NewRequest("PUT", endpoint, rateReq)

	if err != nil {
		return err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	if err != nil {
		return err
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to update video status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (pc *PeerTubeClient) GetAdminToken(ctx context.Context) (*model.PeerTubeTokenResponse, error) {
	cachedKey := pc.generateTokenCacheKey(pc.username)
	cachedToken, err := pc.redisClient.Get(ctx, cachedKey)
	if err == nil && cachedToken != "" {
		var tokenResp model.PeerTubeTokenResponse
		if err := json.Unmarshal([]byte(cachedToken), &tokenResp); err == nil {
			if time.Now().Unix() < (time.Now().Unix() + int64(tokenResp.ExpiresIn) - 60) {
				return &tokenResp, nil
			}
		}
	}

	localClientInfo, err := pc.GetOAuthClient(ctx)

	if err != nil {
		return nil, err
	}

	data := url.Values{}
	data.Set("client_id", localClientInfo.ClientID)
	data.Set("client_secret", localClientInfo.ClientSecret)
	data.Set("grant_type", "password")
	data.Set("username", pc.username)
	data.Set("password", pc.password)
	data.Set("response_type", "code")

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/users/token", pc.baseURL), strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to request token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get token (status %d): %s", resp.StatusCode, string(body))
	}

	var tokenResp model.PeerTubeTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}

	if tokenResp.ExpiresIn > 60 {
		tokenJSON, _ := json.Marshal(tokenResp)
		expiration := time.Duration(tokenResp.ExpiresIn-60) * time.Second
		_ = pc.redisClient.Set(ctx, cachedKey, string(tokenJSON), expiration)
	}

	return &tokenResp, nil
}

func (pc *PeerTubeClient) GetVideoDetails(ctx context.Context, videoUUID, token string) (*model.VideoDetailsResponse, error) {
	endpoint := fmt.Sprintf("/api/v1/videos/%s", videoUUID)
	req, _ := pc.NewRequest("GET", endpoint, nil)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	resp, err := pc.httpClient.Do(req.WithContext(ctx))

	if err != nil {
		fmt.Println(err)
		return nil, fmt.Errorf("failed to fetch video details: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get video details (status %d): %s", resp.StatusCode, string(body))
	}

	var result model.DetailSimpleVideoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to decode video details: %v, body: %s", err, string(body))
	}

	response := model.VideoDetailsResponse{
		DetailSimpleVideoResponse: result,
	}

	if len(result.StreamingPlaylists) > 0 {
		response.PlaylistURL = result.StreamingPlaylists[0].PlaylistURL
	} else if len(result.Files) > 0 {
		response.PlaylistURL = result.Files[0].FileUrl
	}

	return &response, nil
}

func (pc *PeerTubeClient) GetServerStats(ctx context.Context) (*model.PeerTubeServerStats, error) {
	endpoint := "/api/v1/server/stats"
	req, err := pc.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch server stats: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get server stats (status %d): %s", resp.StatusCode, string(body))
	}

	var result model.PeerTubeServerStats
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to decode server stats: %v, body: %s", err, string(body))
	}

	return &result, nil
}

func (pc *PeerTubeClient) NewRequest(method, endpoint string, body interface{}) (*http.Request, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest(method, fmt.Sprintf("%s%s", pc.baseURL, endpoint), reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	return req, nil
}

func (pc *PeerTubeClient) CreateUserAccount(ctx context.Context, userReq model.PeerTubeUserAccount) (*model.PeerTubeUserByUserIDResponse, error) {
	req, err := pc.NewRequest("POST", "/api/v1/users/register", userReq)
	if err != nil {
		return nil, err
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	result, err := pc.GetUserByUsername(ctx, userReq.Username)

	if err != nil {
		return nil, err
	}

	response, err := pc.GetUserByUserID(ctx, result.UserID)

	if err != nil {
		return nil, err
	}

	return response, nil
}

func (pc *PeerTubeClient) GetOAuthClient(ctx context.Context) (*model.PeerTubeOAuthClientResponse, error) {
	req, err := pc.NewRequest("GET", "/api/v1/oauth-clients/local", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create OAuth client request: %w", err)
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to get OAuth client: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get OAuth client (status %d): %s", resp.StatusCode, string(body))
	}

	var clientInfo model.PeerTubeOAuthClientResponse
	if err := json.NewDecoder(resp.Body).Decode(&clientInfo); err != nil {
		return nil, fmt.Errorf("failed to decode OAuth client response: %w", err)
	}

	return &clientInfo, nil
}

func (pc *PeerTubeClient) generateTokenCacheKey(username string) string {
	hash := md5.Sum([]byte(fmt.Sprintf("%s", username)))
	return fmt.Sprintf("peertube:token:%s", hex.EncodeToString(hash[:]))
}

func (pc *PeerTubeClient) ClearUserTokenCache(ctx context.Context, userID string) error {
	cacheKey := pc.generateTokenCacheKey(utils.GenUsernameFromSsoID(userID))
	return pc.redisClient.Del(ctx, cacheKey)
}

func (pc *PeerTubeClient) RequestUserToken(ctx context.Context, username, password string) (*model.PeerTubeTokenResponse, error) {
	localClientInfo, err := pc.GetOAuthClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get OAuth client: %w", err)
	}
	clientID := localClientInfo.ClientID
	clientSecret := localClientInfo.ClientSecret

	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("grant_type", "password")
	data.Set("username", username)
	data.Set("password", password)
	data.Set("response_type", "code")

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/users/token", pc.baseURL), strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to request token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get token for user (status %d): %s", resp.StatusCode, string(body))
	}

	var tokenResp model.PeerTubeTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("failed to decode token response: %w", err)
	}

	return &tokenResp, nil
}

func (pc *PeerTubeClient) GetUserToken(ctx context.Context, username, password string, userID string) (*model.PeerTubeTokenResponse, error) {
	cacheKey := pc.generateTokenCacheKey(utils.GenUsernameFromSsoID(userID))
	cachedToken, err := pc.redisClient.Get(ctx, cacheKey)
	if err == nil && cachedToken != "" {
		var tokenResp model.PeerTubeTokenResponse
		if err := json.Unmarshal([]byte(cachedToken), &tokenResp); err == nil {
			fmt.Sprintf("PeerTube token cache hit %s", username)
			if time.Now().Unix() < (time.Now().Unix() + int64(tokenResp.ExpiresIn) - 60) {
				return &tokenResp, nil
			} else {
				fmt.Sprintf("PeerTube token cache expired %s", username)
			}
		}
	}

	tokenResp, err := pc.RequestUserToken(ctx, username, password)
	if err != nil {
		username = utils.GenUsernameFromSsoID(userID)
		tokenResp, err = pc.RequestUserToken(ctx, username, password)
		if err != nil {
			return nil, err
		}
	}

	fmt.Sprintf("PeerTube token cache miss %s", username)
	if tokenResp.ExpiresIn > 60 {
		tokenJSON, _ := json.Marshal(tokenResp)
		expiration := time.Duration(tokenResp.ExpiresIn-60) * time.Second
		_ = pc.redisClient.Set(ctx, cacheKey, string(tokenJSON), expiration)
	}

	return tokenResp, nil
}

//func (pc *PeerTubeClient) GetUserToken(ctx context.Context, username, password string, userID string) (*model.PeerTubeTokenResponse, error) {
//	cacheKey := pc.generateTokenCacheKey(utils.GenUsernameFromSsoID(userID))
//	cachedToken, err := pc.redisClient.Get(ctx, cacheKey)
//	if err == nil && cachedToken != "" {
//		var tokenResp model.PeerTubeTokenResponse
//		if err := json.Unmarshal([]byte(cachedToken), &tokenResp); err == nil {
//			fmt.Sprintf("PeerTube token cache hit %s", username)
//			if time.Now().Unix() < (time.Now().Unix() + int64(tokenResp.ExpiresIn) - 60) {
//				return &tokenResp, nil
//			} else {
//				fmt.Sprintf("PeerTube token cache expired %s", username)
//			}
//		}
//	}
//
//	localClientInfo, err := pc.GetOAuthClient(ctx)
//	if err != nil {
//		return nil, fmt.Errorf("failed to get OAuth client: %w", err)
//	}
//	clientID := localClientInfo.ClientID
//	clientSecret := localClientInfo.ClientSecret
//
//	data := url.Values{}
//	data.Set("client_id", clientID)
//	data.Set("client_secret", clientSecret)
//	data.Set("grant_type", "password")
//	data.Set("username", username)
//	data.Set("password", password)
//	data.Set("response_type", "code")
//
//	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/users/token", pc.baseURL), strings.NewReader(data.Encode()))
//	if err != nil {
//		return nil, fmt.Errorf("failed to create token request: %w", err)
//	}
//
//	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
//	resp, err := pc.httpClient.Do(req.WithContext(ctx))
//	if err != nil {
//		return nil, fmt.Errorf("failed to request token: %w", err)
//	}
//	defer resp.Body.Close()
//
//	if resp.StatusCode != http.StatusOK {
//		username = utils.GenUsernameFromSsoID(userID)
//		data.Del("username")
//		data.Set("username", username)
//
//		req, err = http.NewRequest("POST", fmt.Sprintf("%s/api/v1/users/token", pc.baseURL), strings.NewReader(data.Encode()))
//		if err != nil {
//			return nil, fmt.Errorf("failed to create token request: %w", err)
//		}
//		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
//
//		respRetry, errRetry := pc.httpClient.Do(req.WithContext(ctx))
//		if errRetry != nil {
//			return nil, fmt.Errorf("failed to request token: %w", errRetry)
//		}
//		defer respRetry.Body.Close()
//
//		if respRetry.StatusCode != http.StatusOK {
//			body, _ := io.ReadAll(respRetry.Body)
//			return nil, fmt.Errorf("failed to get token for user (status %d): %s", respRetry.StatusCode, string(body))
//		}
//
//		resp = respRetry
//	}
//
//	var tokenResp model.PeerTubeTokenResponse
//	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
//		return nil, fmt.Errorf("failed to decode token response: %w", err)
//	}
//
//	fmt.Sprintf("PeerTube token cache miss %s", username)
//	if tokenResp.ExpiresIn > 60 {
//		tokenJSON, _ := json.Marshal(tokenResp)
//		expiration := time.Duration(tokenResp.ExpiresIn-60) * time.Second
//		_ = pc.redisClient.Set(ctx, cacheKey, string(tokenJSON), expiration)
//	}
//
//	return &tokenResp, nil
//}

func (pc *PeerTubeClient) GetUserByUsername(ctx context.Context, username string) (*model.PeerTubeAccountByUsernameResponse, error) {
	endpoint := fmt.Sprintf("/api/v1/accounts/%s", username)
	req, _ := pc.NewRequest("GET", endpoint, nil)
	resp, err := pc.httpClient.Do(req.WithContext(ctx))

	if err != nil {
		return nil, fmt.Errorf("failed to get PeerTube user: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user not found")
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	var result model.PeerTubeAccountByUsernameResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode PeerTube response: %w", err)
	}

	return &result, nil
}

// GetVideoRating checks if a user has liked a video
func (pc *PeerTubeClient) GetVideoRating(ctx context.Context, videoID, token string) (bool, error) {
	endpoint := fmt.Sprintf("/api/v1/users/me/videos/%s/rating", videoID)
	req, err := pc.NewRequest("GET", endpoint, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return false, fmt.Errorf("failed to get video rating: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// Video exists but user hasn't rated it
		return false, nil
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	var ratingResponse struct {
		Rating string `json:"rating"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&ratingResponse); err != nil {
		return false, fmt.Errorf("failed to decode rating response: %w", err)
	}

	return ratingResponse.Rating == "like", nil
}

func (pc *PeerTubeClient) GetUserByUserID(ctx context.Context, userID int) (*model.PeerTubeUserByUserIDResponse, error) {
	endpoint := fmt.Sprintf("/api/v1/users/%d", userID)
	req, err := pc.NewRequest("GET", endpoint, nil)

	if err != nil {
		fmt.Println(err, "ErrorGenPeerTube")
		return nil, err
	}

	tokenResp, err := pc.GetAdminToken(ctx)

	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tokenResp.AccessToken))

	resp, err := pc.httpClient.Do(req.WithContext(ctx))

	if err != nil {
		return nil, fmt.Errorf("failed to get PeerTube user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user not found")
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	var result model.PeerTubeUserByUserIDResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode PeerTube response: %w", err)
	}

	return &result, nil
}

func (pc *PeerTubeClient) InitiateVideoUpload(ctx context.Context, uploadReq model.PeerTubeVideoUploadRequest, token string) (*model.PeerTubeUploadSession, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("name", uploadReq.Name)
	_ = writer.WriteField("privacy", strconv.Itoa(int(uploadReq.Privacy)))
	_ = writer.WriteField("channelId", strconv.Itoa(int(uploadReq.ChannelID)))
	_ = writer.WriteField("waitTranscoding", "true")
	_ = writer.WriteField("nsfw", "false")
	_ = writer.WriteField("filename", uploadReq.FileName)

	if uploadReq.Description != "" {
		_ = writer.WriteField("description", uploadReq.Description)
	}
	if uploadReq.Support != "" {
		_ = writer.WriteField("support", uploadReq.Support)
	}
	if len(uploadReq.Tags) > 0 {
		for _, tag := range uploadReq.Tags {
			_ = writer.WriteField("tags[]", tag)
		}
	}

	if uploadReq.CommentsPolicy != 0 {
		_ = writer.WriteField("commentsPolicy", strconv.Itoa(uploadReq.CommentsPolicy))
	}

	if uploadReq.ThumbnailFile.StrBase64 != "" {
		parts := strings.Split(uploadReq.ThumbnailFile.StrBase64, ",")
		encoded := uploadReq.ThumbnailFile.StrBase64
		if len(parts) == 2 {
			encoded = parts[1]
		}
		if data, err := base64.StdEncoding.DecodeString(encoded); err == nil {
			mimeType := http.DetectContentType(data)
			err := createThumbnailPart(writer, "thumbnailfile", mimeType, mimeType, data)
			if err != nil {
				return nil, err
			}
		}
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close multipart writer: %w", err)
	}

	req, err := http.NewRequest("POST", pc.baseURL+"/api/v1/videos/upload-resumable", body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("x-upload-content-length", fmt.Sprintf("%d", uploadReq.FileSize))
	req.Header.Set("x-upload-content-type", "video/mp4")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to initiate video upload: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	uploadURL := resp.Header.Get("Location")
	if uploadURL == "" {
		return nil, fmt.Errorf("no upload URL provided by PeerTube")
	}

	return &model.PeerTubeUploadSession{
		UploadURL: uploadURL,
		FieldName: "videofile",
	}, nil
}

func (pc *PeerTubeClient) UploadVideoChunk(ctx context.Context, uploadURL string, fileData []byte, contentRange string, token string) (*model.VideoUploadResponse, error) {
	req, err := http.NewRequest("PUT", uploadURL, bytes.NewBuffer(fileData))
	if err != nil {
		return nil, fmt.Errorf("failed to create upload request: %w", err)
	}

	req.Header.Set("Content-Range", contentRange)
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to upload chunk: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	if resp.StatusCode == http.StatusOK {
		var videoResp model.VideoUploadResponse
		if err := json.NewDecoder(resp.Body).Decode(&videoResp); err != nil {
			return &videoResp, nil
		}
		details, err := pc.GetVideoDetails(ctx, videoResp.Video.UUID, token)
		if err != nil {
			return nil, fmt.Errorf("failed to get video details: %w", err)
		}
		videoResp.Details = details
		return &videoResp, nil
	} else {
		return nil, nil
	}
}

func (pc *PeerTubeClient) UpdateVideoStatus(ctx context.Context, videoID string, privacy model.PeerTubeVideoPrivacy, token string) error {
	updateReq := map[string]interface{}{
		"privacy": privacy,
	}

	endpoint := fmt.Sprintf("/api/v1/videos/%s", videoID)
	req, err := pc.NewRequest("PUT", endpoint, updateReq)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	if err != nil {
		return err
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to update video status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (pc *PeerTubeClient) UpdateVideo(ctx context.Context, videoID string, updateReq model.PeerTubeVideoUpdateRequest, token string) error {
	endpoint := fmt.Sprintf("/api/v1/videos/%s", videoID)
	req, err := pc.NewRequest("PUT", endpoint, updateReq)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	if err != nil {
		return err
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to update video: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (pc *PeerTubeClient) UpdateVideoMultipart(ctx context.Context, videoID string, updateReq model.PeerTubeVideoUpdateRequest, token string) error {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	if updateReq.Name != "" {
		_ = writer.WriteField("name", updateReq.Name)
	}
	if updateReq.Description != "" {
		_ = writer.WriteField("description", updateReq.Description)
	}
	if updateReq.Support != "" {
		_ = writer.WriteField("support", updateReq.Support)
	}
	if len(updateReq.Tags) > 0 {
		for _, tag := range updateReq.Tags {
			_ = writer.WriteField("tags", tag)
		}
	}
	if updateReq.CommentsPolicy != nil {
		_ = writer.WriteField("commentsPolicy", strconv.Itoa(*updateReq.CommentsPolicy))
	}

	if updateReq.ThumbnailFile.StrBase64 != "" {
		parts := strings.Split(updateReq.ThumbnailFile.StrBase64, ",")
		encoded := updateReq.ThumbnailFile.StrBase64
		if len(parts) == 2 {
			encoded = parts[1]
		}
		if data, err := base64.StdEncoding.DecodeString(encoded); err == nil {
			mimeType := http.DetectContentType(data)
			err := createThumbnailPart(writer, "thumbnailfile", mimeType, mimeType, data)
			if err != nil {
				return err
			}
		}
	}

	_ = writer.Close()

	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/api/v1/videos/%s", pc.baseURL, videoID), body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to update video: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

func createThumbnailPart(w *multipart.Writer, fieldName, ext, mimeType string, data []byte) error {
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="thumbnail%s"`, fieldName, ext))
	h.Set("Content-Type", mimeType)
	part, err := w.CreatePart(h)
	if err != nil {
		return err
	}
	_, err = part.Write(data)
	return err
}

func (pc *PeerTubeClient) DeleteVideo(ctx context.Context, videoID string) error {
	endpoint := fmt.Sprintf("/api/v1/videos/%s", videoID)
	req, err := pc.NewRequest("DELETE", endpoint, nil)
	if err != nil {
		return err
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to delete video: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (pc *PeerTubeClient) ListVideos(ctx context.Context, params model.PeerTubeListVideosParams, token *string) (*model.PeerTubeListVideosResponse, error) {
	q := url.Values{}
	if params.Start > 0 {
		q.Set("start", fmt.Sprintf("%d", params.Start))
	}
	if params.Count > 0 {
		q.Set("count", fmt.Sprintf("%d", params.Count))
	}
	if params.Sort != "" {
		q.Set("sort", params.Sort)
	}
	if params.Search != nil {
		q.Set("search", *params.Search)
	}

	if token != nil {
		if params.Privacy != nil {
			if *params.Privacy != int(model.PTPassword) {
				q.Set("privacyOneOf", fmt.Sprintf("%d", *params.Privacy))
			}
		} else {
			q.Set("privacyOneOf", fmt.Sprintf("%d", model.PTPublic))
			q.Add("privacyOneOf", fmt.Sprintf("%d", model.PTUnlisted))
			q.Add("privacyOneOf", fmt.Sprintf("%d", model.PTPrivate))
		}
	}
	if len(params.Tags) > 0 {
		for _, tag := range params.Tags {
			q.Add("tagsOneOf", tag)
		}
	}
	//if params.Account != nil {
	//	q.Set("accountId", fmt.Sprintf("%d", *params.Account))
	//}

	endpoint := "/api/v1/videos?" + q.Encode()

	if params.Username != nil {
		//q.Del("include")
		//q.Del("autoTagOneOf")
		//q.Del("privacyOneOf")
		endpoint = fmt.Sprintf("/api/v1/accounts/%s/videos?%s", *params.Username, q.Encode())
	}

	fmt.Println(endpoint)

	req, err := pc.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	if token != nil {
		fmt.Println("peertube client token: ", *token)
		req.Header.Set("Authorization", "Bearer "+*token)
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}
	var out model.PeerTubeListVideosResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decode list videos: %w", err)
	}
	return &out, nil
}

func (pc *PeerTubeClient) CreateComment(ctx context.Context, videoID string, req model.CreatePeerTubeCommentRequest, token string) (*model.PeerTubeComment, error) {
	endpoint := fmt.Sprintf("/api/v1/videos/%s/comment-threads", videoID)

	if req.InReplyToID != nil {
		endpoint = fmt.Sprintf("/api/v1/videos/%s/comments/%d", videoID, *req.InReplyToID)
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", fmt.Sprintf("%s%s", pc.baseURL, endpoint), bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := pc.httpClient.Do(httpReq.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	var result model.PeerTubeCommentThread
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result.Comment, nil
}

func (pc *PeerTubeClient) GetCommentThreads(ctx context.Context, videoID string, token *string, start, count int) (*model.PeerTubeCommentThreadOnlyResponse, error) {
	q := url.Values{}
	q.Set("start", fmt.Sprintf("%d", start))
	q.Set("count", fmt.Sprintf("%d", count))
	q.Set("sort", "-createdAt")

	endpoint := fmt.Sprintf("/api/v1/videos/%s/comment-threads?%s", videoID, q.Encode())
	req, err := pc.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if token != nil {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", *token))
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	var result model.PeerTubeCommentThreadOnlyResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func (pc *PeerTubeClient) GetCommentReplies(ctx context.Context, videoID string, threadID int, token *string, start *int, count *int) (*model.PeerTubeCommentThreadResponse, error) {
	q := url.Values{}

	if start != nil {
		q.Set("start", fmt.Sprintf("%d", start))
	}
	if count != nil {
		q.Set("count", fmt.Sprintf("%d", count))
	}

	q.Set("sort", "-createdAt")

	endpoint := fmt.Sprintf("/api/v1/videos/%s/comment-threads/%d?%s", videoID, threadID, q.Encode())
	req, err := pc.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if token != nil {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", *token))
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to get replies: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	var result model.PeerTubeCommentThreadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func (pc *PeerTubeClient) UpdateUser(ctx context.Context, userId int, req model.UpdateUserRequest, mapping model.PeerTubeUserMapping) error {
	tokenResp, err := pc.GetAdminToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to get user token: %w", err)
	}
	endpoint := fmt.Sprintf("/api/v1/users/%d", userId)
	reqBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("PUT", fmt.Sprintf("%s%s", pc.baseURL, endpoint), bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tokenResp.AccessToken))

	resp, err := pc.httpClient.Do(httpReq.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to update comment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	cacheKey := pc.generateTokenCacheKey(mapping.PeerTubeUsername)
	second := 60 * 10
	err = redisService.RedisService().WithDistributedLock(ctx, cacheKey, int64(second), func(ctx context.Context) error {
		err = pc.redisClient.Del(ctx, cacheKey)
		if err != nil {
			return err
		}
		return err
	})

	if resp.StatusCode == http.StatusNoContent {
		return nil
	}

	return nil
}

func (pc *PeerTubeClient) UpdateComment(ctx context.Context, videoID string, commentID int, req model.UpdatePeerTubeCommentRequest, token string) (*model.PeerTubeComment, error) {
	endpoint := fmt.Sprintf("/api/v1/videos/%s/comments/%d", videoID, commentID)
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("PUT", fmt.Sprintf("%s%s", pc.baseURL, endpoint), bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := pc.httpClient.Do(httpReq.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	var result model.PeerTubeComment
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func (pc *PeerTubeClient) DeleteComment(ctx context.Context, videoID string, commentID int, token string) error {
	endpoint := fmt.Sprintf("/api/v1/videos/%s/comments/%d", videoID, commentID)
	req, err := pc.NewRequest("DELETE", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (pc *PeerTubeClient) GetFlattenedComments(ctx context.Context, videoID string, token *string, start, count int) (*model.PeerTubeFlattenedCommentsResponse, error) {
	threads, err := pc.GetCommentThreads(ctx, videoID, token, start, count)
	var (
		ptCommenterIds []int
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get comment threads: %w", err)
	}

	var flattenedComments []model.PeerTubeFlattenedComment
	var listReplies []model.PeerTubeComment
	mappedAccountIds := make(map[int]int)
	deletedCommentIds := make(map[string]bool)

	for _, thread := range threads.Data {
		if thread.IsDeleted {
			deletedCommentIds[strconv.Itoa(thread.ID)] = true
			continue
		}
		if _, ok := mappedAccountIds[thread.Account.ID]; !ok {
			ptCommenterIds = append(ptCommenterIds, thread.Account.ID)
			mappedAccountIds[thread.Account.ID] = thread.Account.ID
		}

		rootComment := thread

		flattenedComment := model.PeerTubeFlattenedComment{
			Comment: rootComment,
			Replies: []model.PeerTubeComment{},
		}

		if rootComment.TotalReplies > 0 {
			var replies *model.PeerTubeCommentThreadResponse

			if token != nil {
				replies, err = pc.GetCommentReplies(ctx, videoID, rootComment.ThreadID, token, nil, nil)
			} else {
				replies, err = pc.GetCommentReplies(ctx, videoID, rootComment.ThreadID, nil, nil, nil)
			}
			if err != nil {
				return nil, fmt.Errorf("failed to get replies for thread %d: %w", rootComment.ID, err)
			}

			flattenedReplies := pc.flattenRepliesWithDeletedMap(replies.Children, deletedCommentIds)
			flattenedComment.Replies = flattenedReplies
			listReplies = append(listReplies, flattenedReplies...)
		}

		flattenedComments = append(flattenedComments, flattenedComment)
	}

	if len(listReplies) > 0 {
		for _, reply := range listReplies {
			if _, ok := mappedAccountIds[reply.Account.ID]; !ok {
				ptCommenterIds = append(ptCommenterIds, reply.Account.ID)
				mappedAccountIds[reply.Account.ID] = reply.Account.ID
			}
		}
	}

	return &model.PeerTubeFlattenedCommentsResponse{
		Comments:   flattenedComments,
		Total:      threads.Total,
		AccountIds: ptCommenterIds,
	}, nil
}

func (pc *PeerTubeClient) flattenRepliesWithDeletedMap(threads []model.SingleCommentThread, deletedCommentIds map[string]bool) []model.PeerTubeComment {
	var flattened []model.PeerTubeComment

	for _, thread := range threads {
		comment := thread.Comment
		commentID := strconv.Itoa(comment.ID)
		if comment.IsDeleted {
			deletedCommentIds[commentID] = true
			continue
		}
		if comment.InReplyToID != 0 {
			if deletedCommentIds[strconv.Itoa(comment.InReplyToID)] {
				deletedCommentIds[commentID] = true
				continue
			}
		}

		flattened = append(flattened, comment)

		if len(thread.Children) > 0 {
			nestedReplies := pc.flattenRepliesWithDeletedMap(thread.Children, deletedCommentIds)
			flattened = append(flattened, nestedReplies...)
		}
	}

	return flattened
}

type UserRatingsResponse struct {
	Data []struct {
		Video model.PeerTubeVideoItem `json:"video"`
	} `json:"data"`
	Total int `json:"total"`
}

func (pc *PeerTubeClient) GetUserRatings(ctx context.Context, username, rating string, start, count int, token string) (*UserRatingsResponse, error) {
	q := url.Values{}
	q.Set("rating", rating)
	if start > 0 {
		q.Set("start", fmt.Sprintf("%d", start))
	}
	if count > 0 {
		q.Set("count", fmt.Sprintf("%d", count))
	}

	endpoint := fmt.Sprintf("/api/v1/accounts/%s/ratings?%s", username, q.Encode())

	req, err := pc.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := pc.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PeerTube API error (%d): %s", resp.StatusCode, string(body))
	}

	fmt.Println(endpoint)

	var out UserRatingsResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decode user ratings: %w", err)
	}
	return &out, nil
}
