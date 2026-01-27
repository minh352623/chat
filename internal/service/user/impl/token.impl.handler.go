package impl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"ecom/global"
	"ecom/internal/repo"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type tokenImplHandler struct {
	userRepo repo.IUserRepository
}

func NewTokenImplHandler() user.ITokenHandler {
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	return &tokenImplHandler{
		userRepo: repo.NewUserRepository(db),
	}
}

func (h *tokenImplHandler) RequestAccessToken(ctx context.Context, req *dtos.LoginRequestDTO) (*dtos.TokenResponseDTO, error) {
	userInfo, err := h.userRepo.FindByUsernameAndEmail(ctx, req.Username)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			global.Logger.Error("User not found", zap.String("username", req.Username))
			return nil, errors.New("invalid credentials")
		}
		global.Logger.Error("Failed to find userInfo", zap.Error(err))
		return nil, errors.New("database error")
	}

	if userInfo.IsDeleted {
		return nil, errors.New("userInfo account is deleted")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userInfo.Password), []byte(req.Password)); err != nil {
		global.Logger.Error("Password verification failed", zap.String("username", req.Username))
		return nil, errors.New("invalid credentials")
	}

	// Check if userInfo has existing valid tokens
	existingTokens, err := h.getExistingValidTokens(ctx, userInfo.ID)
	if err == nil && existingTokens != nil {
		global.Logger.Info("Returning existing valid tokens", zap.String("userId", userInfo.ID))
		return existingTokens, nil
	}

	var (
		accessToken  string
		expiresIn    int64
		refreshToken string
		wg           sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		accessToken, expiresIn, err = h.generateAccessToken(userInfo)
		if err != nil {
			return
		}
	}()
	go func() {
		defer wg.Done()
		refreshToken, err = h.generateRefreshToken(userInfo)
		if err != nil {
			return
		}
	}()
	wg.Wait()

	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	// Store refresh token and token mapping
	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := h.storeRefreshToken(ctx, userInfo.ID, refreshToken); err != nil {
			global.Logger.Error("Failed to store refresh token", zap.Error(err))
		}
	}()
	go func() {
		defer wg.Done()
		if err := h.storeTokenMapping(ctx, userInfo.ID, accessToken, refreshToken); err != nil {
			global.Logger.Error("Failed to store token mapping", zap.Error(err))
		}
	}()
	wg.Wait()

	global.Logger.Info("User logged in successfully with new tokens", zap.String("userId", userInfo.ID), zap.String("username", userInfo.Username))

	return &dtos.TokenResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         userInfo,
		Email:        userInfo.Email,
		GivenName:    userInfo.FirstName,
		FamilyName:   userInfo.LastName,
	}, nil
}

func (h *tokenImplHandler) RefreshAccessToken(ctx context.Context, req *dtos.RefreshTokenRequestDTO) (*dtos.TokenResponseDTO, error) {
	claims, err := h.validateToken(req.RefreshToken, "refresh")
	if err != nil {
		global.Logger.Error("Invalid refresh token", zap.Error(err))
		return nil, errors.New("invalid refresh token")
	}

	if h.isTokenBlacklisted(ctx, req.RefreshToken) {
		return nil, errors.New("refresh token is revoked")
	}

	//existingTokens, err := h.getExistingValidTokens(ctx, claims.UserID)
	//if err == nil && existingTokens != nil && existingTokens.RefreshToken == req.RefreshToken {
	//	accessValidation, err := h.ValidateAccessToken(ctx, existingTokens.AccessToken)
	//	if err == nil && accessValidation.Valid {
	//		global.Logger.Info("Returning existing valid tokens during refresh", zap.String("userId", claims.UserID))
	//		return existingTokens, nil
	//	}
	//}

	userBaseInfo, err := h.userRepo.FindByUsernameAndEmail(ctx, claims.Username)
	if err != nil {
		global.Logger.Error("User not found during refresh", zap.String("username", claims.Username))
		return nil, errors.New("user not found")
	}

	if userBaseInfo.IsDeleted {
		return nil, errors.New("user account is deleted")
	}

	accessToken, expiresIn, err := h.generateAccessToken(userBaseInfo)
	if err != nil {
		global.Logger.Error("Failed to generate new access token", zap.Error(err))
		return nil, errors.New("failed to generate token")
	}

	refreshToken, err := h.generateRefreshToken(userBaseInfo)
	if err != nil {
		global.Logger.Error("Failed to generate new refresh token", zap.Error(err))
		return nil, errors.New("failed to generate token")
	}

	h.blacklistToken(ctx, req.RefreshToken)

	if err := h.storeRefreshToken(ctx, userBaseInfo.ID, refreshToken); err != nil {
		global.Logger.Error("Failed to store new refresh token", zap.Error(err))
	}

	if err := h.storeTokenMapping(ctx, userBaseInfo.ID, accessToken, refreshToken); err != nil {
		global.Logger.Error("Failed to store new token mapping", zap.Error(err))
	}

	global.Logger.Info("Token refreshed successfully", zap.String("userId", userBaseInfo.ID))

	return &dtos.TokenResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         userBaseInfo,
		Email:        userBaseInfo.Email,
		GivenName:    userBaseInfo.FirstName,
		FamilyName:   userBaseInfo.LastName,
	}, nil
}

func (h *tokenImplHandler) ValidateAccessToken(ctx context.Context, token string) (*dtos.TokenValidationDTO, error) {
	token = strings.TrimPrefix(token, "Bearer ")

	if h.isTokenBlacklisted(ctx, token) {
		return &dtos.TokenValidationDTO{Valid: false}, nil
	}

	claims, err := h.validateToken(token, "access")
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return &dtos.TokenValidationDTO{Valid: false}, nil
		}
		return &dtos.TokenValidationDTO{Valid: false}, nil
	}

	return &dtos.TokenValidationDTO{
		Valid:      true,
		UserID:     claims.UserID,
		Username:   claims.Username,
		ExpiresAt:  claims.ExpiresAt,
		IssuedAt:   claims.IssuedAt,
		TokenType:  claims.TokenType,
		Email:      claims.Email,
		GivenName:  claims.GivenName,
		FamilyName: claims.FamilyName,
	}, nil
}

func (h *tokenImplHandler) Logout(ctx context.Context, token string) error {
	token = strings.TrimPrefix(token, "Bearer ")

	claims, err := h.validateToken(token, "access")
	if err != nil {
		global.Logger.Error("Invalid token during logout", zap.Error(err))
		return errors.New("invalid token")
	}

	if err := h.blacklistToken(ctx, token); err != nil {
		global.Logger.Error("Failed to blacklist access token", zap.Error(err))
		return errors.New("failed to logout")
	}

	if err := h.clearTokenMapping(ctx, claims.UserID); err != nil {
		global.Logger.Error("Failed to clear token mapping", zap.Error(err))
	}

	if err := h.blacklistUserRefreshTokens(ctx, claims.UserID); err != nil {
		global.Logger.Error("Failed to blacklist user refresh tokens", zap.Error(err))
		// Continue even if this fails
	}

	global.Logger.Info("User logged out successfully", zap.String("userId", claims.UserID))
	return nil
}

func (h *tokenImplHandler) generateAccessToken(user *dtos.UserBaseInfo) (string, int64, error) {
	expirationTime, err := time.ParseDuration(global.Config.Security.Jwt.AtExpiration)
	if err != nil {
		return "", 0, fmt.Errorf("invalid access token expiration: %w", err)
	}

	claims := jwt.MapClaims{
		"userId":     user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"givenName":  user.FirstName,
		"familyName": user.LastName,
		"iat":        time.Now().Unix(),
		"exp":        time.Now().Add(expirationTime).Unix(),
		"tokenType":  "access",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(global.Config.Security.Jwt.Secret))
	if err != nil {
		return "", 0, err
	}

	return tokenString, int64(expirationTime.Seconds()), nil
}

func (h *tokenImplHandler) generateRefreshToken(user *dtos.UserBaseInfo) (string, error) {
	expirationTime, err := time.ParseDuration(global.Config.Security.Jwt.RtExpiration)
	if err != nil {
		return "", fmt.Errorf("invalid refresh token expiration: %w", err)
	}

	claims := jwt.MapClaims{
		"userId":     user.ID,
		"username":   user.Username,
		"iat":        time.Now().Unix(),
		"exp":        time.Now().Add(expirationTime).Unix(),
		"tokenType":  "refresh",
		"email":      user.Email,
		"givenName":  user.LastName,
		"familyName": user.FirstName,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(global.Config.Security.Jwt.Secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (h *tokenImplHandler) validateToken(tokenString, expectedType string) (*dtos.TokenClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(global.Config.Security.Jwt.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	// Check token type
	tokenType, ok := claims["tokenType"].(string)
	if !ok || tokenType != expectedType {
		return nil, errors.New("invalid token type")
	}

	// Extract claims
	userID, ok := claims["userId"].(string)
	if !ok {
		return nil, errors.New("invalid user ID in token")
	}

	username, ok := claims["username"].(string)
	if !ok {
		return nil, errors.New("invalid username in token")
	}

	iat, ok := claims["iat"].(float64)
	if !ok {
		return nil, errors.New("invalid issued at in token")
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return nil, errors.New("invalid expires at in token")
	}

	// Check token type
	email, ok := claims["email"].(string)
	if !ok || tokenType != expectedType {
		return nil, errors.New("invalid email")
	}

	// Extract claims
	givenName, ok := claims["givenName"].(string)
	if !ok {
		return nil, errors.New("invalid givenName in token")
	}

	familyName, ok := claims["familyName"].(string)
	if !ok {
		return nil, errors.New("invalid familyName in token")
	}

	return &dtos.TokenClaims{
		UserID:     userID,
		Username:   username,
		IssuedAt:   time.Unix(int64(iat), 0),
		ExpiresAt:  time.Unix(int64(exp), 0),
		TokenType:  tokenType,
		Email:      email,
		GivenName:  givenName,
		FamilyName: familyName,
	}, nil
}

func (h *tokenImplHandler) storeRefreshToken(ctx context.Context, userID, refreshToken string) error {
	key := h.getUserRTKey(userID)
	if err := global.Rdb.SAdd(ctx, key, refreshToken).Err(); err != nil {
		return err
	}
	expiration, _ := time.ParseDuration(global.Config.Security.Jwt.RtExpiration)
	global.Rdb.Expire(ctx, key, expiration)
	return nil
}

func (h *tokenImplHandler) blacklistToken(ctx context.Context, token string) error {
	t, _, err := new(jwt.Parser).ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return err
	}

	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return errors.New("invalid claims")
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return errors.New("no exp claim")
	}

	expiresAt := time.Unix(int64(exp), 0)
	ttl := time.Until(expiresAt)

	if ttl <= 0 {
		return nil
	}

	key := h.getBlacklistKey(token)
	return global.Rdb.Set(ctx, key, "1", ttl).Err()
}

func (h *tokenImplHandler) isTokenBlacklisted(ctx context.Context, token string) bool {
	key := h.getBlacklistKey(token)
	exists, err := global.Rdb.Exists(ctx, key).Result()
	return err == nil && exists > 0
}

func (h *tokenImplHandler) blacklistUserRefreshTokens(ctx context.Context, userID string) error {
	key := h.getUserRTKey(userID)
	tokens, err := global.Rdb.SMembers(ctx, key).Result()
	if err != nil {
		return err
	}

	for _, token := range tokens {
		h.blacklistToken(ctx, token)
	}

	return global.Rdb.Del(ctx, key).Err()
}

func (h *tokenImplHandler) getExistingValidTokens(ctx context.Context, userID string) (*dtos.TokenResponseDTO, error) {
	key := h.getUserTMKey(userID)
	mapping, err := global.Rdb.HGetAll(ctx, key).Result()
	if err != nil || len(mapping) == 0 {
		return nil, errors.New("no existing tokens found")
	}

	accessToken := mapping["at"]
	refreshToken := mapping["rt"]

	// Validate access token
	accessValidation, err := h.ValidateAccessToken(ctx, accessToken)
	if err != nil || !accessValidation.Valid {
		return nil, errors.New("access token invalid or expired")
	}

	// Validate refresh token
	_, err = h.validateToken(refreshToken, "refresh")
	if err != nil {
		return nil, errors.New("refresh token invalid or expired")
	}

	if h.isTokenBlacklisted(ctx, refreshToken) {
		return nil, errors.New("refresh token is blacklisted")
	}

	// Fetch user info
	user, err := h.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &dtos.TokenResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(accessValidation.ExpiresAt).Seconds()),
		User:         user,
		Email:        user.Email,
		GivenName:    user.FirstName,
		FamilyName:   user.LastName,
	}, nil
}

func (h *tokenImplHandler) storeTokenMapping(ctx context.Context, userID, accessToken, refreshToken string) error {
	key := h.getUserTMKey(userID)
	data := map[string]interface{}{
		"at": accessToken,
		"rt": refreshToken,
	}
	if err := global.Rdb.HSet(ctx, key, data).Err(); err != nil {
		return err
	}
	expiration, _ := time.ParseDuration(global.Config.Security.Jwt.RtExpiration)
	return global.Rdb.Expire(ctx, key, expiration).Err()
}

func (h *tokenImplHandler) clearTokenMapping(ctx context.Context, userID string) error {
	key := h.getUserTMKey(userID)
	return global.Rdb.Del(ctx, key).Err()
}

func (h *tokenImplHandler) getTokenHash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (h *tokenImplHandler) getBlacklistKey(token string) string {
	return fmt.Sprintf("bl:%s", h.getTokenHash(token))
}

func (h *tokenImplHandler) getUserRTKey(userID string) string {
	return fmt.Sprintf("user:%s:rt", userID)
}

func (h *tokenImplHandler) getUserTMKey(userID string) string {
	return fmt.Sprintf("user:%s:tm", userID)
}
