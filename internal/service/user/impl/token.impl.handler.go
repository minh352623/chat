package impl

import (
	"context"
	"crypto/sha256"
	"ecom/global"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"ecom/internal/repo"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/sync/errgroup"
)

const (
	// Token types
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
	BearerTokenType  = "Bearer"
 
	// Redis key patterns
	BlacklistKeyPrefix = "bl:"
	UserRTKeyPattern   = "user:%s:rt"
	UserTMKeyPattern   = "user:%s:tm"

	// Token mapping keys
	AccessTokenKey  = "at"
	RefreshTokenKey = "rt"
)

type tokenImplHandler struct {
	userRepo repo.IUserRepository
	logger   *slog.Logger
}

func NewTokenImplHandler(userRepo repo.IUserRepository, logger *slog.Logger) user.ITokenHandler {
	return &tokenImplHandler{
		userRepo: userRepo,
		logger:   logger,
	}
}

func (t *tokenImplHandler) RequestAccessToken(ctx context.Context, req *dtos.LoginRequestDTO) (*dtos.TokenResponseDTO, error) {
	// Guard clause: validate input
	if req == nil {
		return nil, fmt.Errorf("login request cannot be nil")
	}
	if req.Username == "" {
		return nil, fmt.Errorf("username cannot be empty")
	}
	if req.Password == "" {
		return nil, fmt.Errorf("password cannot be empty")
	}

	userInfo, err := t.userRepo.FindByUsernameAndEmail(ctx, req.Username)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			t.logger.Error("user not found", "username", req.Username)
			return nil, fmt.Errorf("invalid credentials")
		}
		t.logger.Error("failed to find user", "username", req.Username, "error", err)
		return nil, fmt.Errorf("database error: %w", err)
	}

	// Guard clause: check user status
	if userInfo.IsDeleted {
		return nil, fmt.Errorf("user account is deleted")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userInfo.Password), []byte(req.Password)); err != nil {
		t.logger.Error("password verification failed", "username", req.Username)
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user has existing valid tokens
	existingTokens, err := t.getExistingValidTokens(ctx, userInfo.ID)
	if err == nil && existingTokens != nil {
		t.logger.Info("returning existing valid tokens", "userId", userInfo.ID)
		return existingTokens, nil
	}

	// Use errgroup for concurrent token generation with proper error handling
	g, _ := errgroup.WithContext(ctx)

	var (
		accessToken  string
		expiresIn    int64
		refreshToken string
	)

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in access token generation", "error", r)
			}
		}()
		var err error
		accessToken, expiresIn, err = t.generateAccessToken(userInfo)
		if err != nil {
			return fmt.Errorf("failed to generate access token: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in refresh token generation", "error", r)
			}
		}()
		var err error
		refreshToken, err = t.generateRefreshToken(userInfo)
		if err != nil {
			return fmt.Errorf("failed to generate refresh token: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("token generation failed: %w", err)
	}

	// Store tokens concurrently with errgroup
	storageGroup, storageCtx := errgroup.WithContext(ctx)

	storageGroup.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in refresh token storage", "error", r)
			}
		}()
		if err := t.storeRefreshToken(storageCtx, userInfo.ID, refreshToken); err != nil {
			t.logger.Error("failed to store refresh token", "error", err)
			return fmt.Errorf("failed to store refresh token: %w", err)
		}
		return nil
	})

	storageGroup.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in token mapping storage", "error", r)
			}
		}()
		if err := t.storeTokenMapping(storageCtx, userInfo.ID, accessToken, refreshToken); err != nil {
			t.logger.Error("failed to store token mapping", "error", err)
			return fmt.Errorf("failed to store token mapping: %w", err)
		}
		return nil
	})

	// Continue even if storage fails, but log the error
	if err := storageGroup.Wait(); err != nil {
		t.logger.Error("token storage encountered issues", "error", err)
	}

	t.logger.Info("user logged in successfully with new tokens", "userId", userInfo.ID, "username", userInfo.Username)

	return &dtos.TokenResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    BearerTokenType,
		ExpiresIn:    expiresIn,
		User:         userInfo,
		Email:        userInfo.Email,
		GivenName:    userInfo.FirstName,
		FamilyName:   userInfo.LastName,
	}, nil
}

func (t *tokenImplHandler) RefreshAccessToken(ctx context.Context, req *dtos.RefreshTokenRequestDTO) (*dtos.TokenResponseDTO, error) {
	// Guard clause: validate input
	if req == nil {
		return nil, fmt.Errorf("refresh token request cannot be nil")
	}
	if req.RefreshToken == "" {
		return nil, fmt.Errorf("refresh token cannot be empty")
	}

	claims, err := t.validateToken(req.RefreshToken, RefreshTokenType)
	if err != nil {
		t.logger.Error("invalid refresh token", "error", err)
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	if t.isTokenBlacklisted(ctx, req.RefreshToken) {
		return nil, fmt.Errorf("refresh token is revoked")
	}

	userBaseInfo, err := t.userRepo.FindByUsernameAndEmail(ctx, claims.Username)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			t.logger.Error("user not found during refresh", "username", claims.Username)
			return nil, fmt.Errorf("user not found")
		}
		t.logger.Error("failed to find user during refresh", "username", claims.Username, "error", err)
		return nil, fmt.Errorf("database error: %w", err)
	}

	// Guard clause: check user status
	if userBaseInfo.IsDeleted {
		return nil, fmt.Errorf("user account is deleted")
	}

	// Use errgroup for concurrent token generation
	g, _ := errgroup.WithContext(ctx)

	var (
		accessToken  string
		expiresIn    int64
		refreshToken string
	)

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in access token generation during refresh", "error", r)
			}
		}()
		var err error
		accessToken, expiresIn, err = t.generateAccessToken(userBaseInfo)
		if err != nil {
			return fmt.Errorf("failed to generate new access token: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in refresh token generation during refresh", "error", r)
			}
		}()
		var err error
		refreshToken, err = t.generateRefreshToken(userBaseInfo)
		if err != nil {
			return fmt.Errorf("failed to generate new refresh token: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("token generation failed: %w", err)
	}

	// Blacklist old refresh token
	t.blacklistToken(ctx, req.RefreshToken)

	// Store new tokens concurrently
	storageGroup, storageCtx := errgroup.WithContext(ctx)

	storageGroup.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in refresh token storage during refresh", "error", r)
			}
		}()
		if err := t.storeRefreshToken(storageCtx, userBaseInfo.ID, refreshToken); err != nil {
			t.logger.Error("failed to store new refresh token", "error", err)
			return fmt.Errorf("failed to store new refresh token: %w", err)
		}
		return nil
	})

	storageGroup.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in token mapping storage during refresh", "error", r)
			}
		}()
		if err := t.storeTokenMapping(storageCtx, userBaseInfo.ID, accessToken, refreshToken); err != nil {
			t.logger.Error("failed to store new token mapping", "error", err)
			return fmt.Errorf("failed to store new token mapping: %w", err)
		}
		return nil
	})

	// Continue even if storage fails, but log the error
	if err := storageGroup.Wait(); err != nil {
		t.logger.Error("token storage encountered issues during refresh", "error", err)
	}

	t.logger.Info("token refreshed successfully", "userId", userBaseInfo.ID)

	return &dtos.TokenResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    BearerTokenType,
		ExpiresIn:    expiresIn,
		User:         userBaseInfo,
		Email:        userBaseInfo.Email,
		GivenName:    userBaseInfo.FirstName,
		FamilyName:   userBaseInfo.LastName,
	}, nil
}

func (t *tokenImplHandler) ValidateAccessToken(ctx context.Context, token string) (*dtos.TokenValidationDTO, error) {
	// Guard clause: validate input
	if token == "" {
		return &dtos.TokenValidationDTO{Valid: false}, nil
	}

	token = strings.TrimPrefix(token, BearerTokenType+" ")

	if t.isTokenBlacklisted(ctx, token) {
		return &dtos.TokenValidationDTO{Valid: false}, nil
	}

	claims, err := t.validateToken(token, AccessTokenType)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return &dtos.TokenValidationDTO{Valid: false}, nil
		}
		t.logger.Error("token validation failed", "error", err)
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

func (t *tokenImplHandler) Logout(ctx context.Context, token string) error {
	// Guard clause: validate input
	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	token = strings.TrimPrefix(token, BearerTokenType+" ")

	claims, err := t.validateToken(token, AccessTokenType)
	if err != nil {
		t.logger.Error("invalid token during logout", "error", err)
		return fmt.Errorf("invalid token: %w", err)
	}

	// Use errgroup for concurrent logout operations
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in token blacklisting during logout", "error", r)
			}
		}()
		if err := t.blacklistToken(gCtx, token); err != nil {
			t.logger.Error("failed to blacklist access token", "error", err)
			return fmt.Errorf("failed to blacklist access token: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in token mapping cleanup during logout", "error", r)
			}
		}()
		if err := t.clearTokenMapping(gCtx, claims.UserID); err != nil {
			t.logger.Error("failed to clear token mapping", "error", err)
			return fmt.Errorf("failed to clear token mapping: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		defer func() {
			if r := recover(); r != nil {
				t.logger.Error("panic in refresh token blacklisting during logout", "error", r)
			}
		}()
		if err := t.blacklistUserRefreshTokens(gCtx, claims.UserID); err != nil {
			t.logger.Error("failed to blacklist user refresh tokens", "error", err)
			// Continue even if this fails - non-critical for logout
			return nil
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return fmt.Errorf("logout operations failed: %w", err)
	}

	t.logger.Info("user logged out successfully", "userId", claims.UserID)
	return nil
}

func (t *tokenImplHandler) generateAccessToken(user *dtos.UserBaseInfo) (string, int64, error) {
	// Guard clause: validate input
	if user == nil {
		return "", 0, fmt.Errorf("user cannot be nil")
	}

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
		"tokenType":  AccessTokenType,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(global.Config.Security.Jwt.Secret))
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign access token: %w", err)
	}

	return tokenString, int64(expirationTime.Seconds()), nil
}

func (t *tokenImplHandler) generateRefreshToken(user *dtos.UserBaseInfo) (string, error) {
	// Guard clause: validate input
	if user == nil {
		return "", fmt.Errorf("user cannot be nil")
	}

	expirationTime, err := time.ParseDuration(global.Config.Security.Jwt.RtExpiration)
	if err != nil {
		return "", fmt.Errorf("invalid refresh token expiration: %w", err)
	}

	claims := jwt.MapClaims{
		"userId":     user.ID,
		"username":   user.Username,
		"iat":        time.Now().Unix(),
		"exp":        time.Now().Add(expirationTime).Unix(),
		"tokenType":  RefreshTokenType,
		"email":      user.Email,
		"givenName":  user.FirstName, // Fixed: was LastName
		"familyName": user.LastName,  // Fixed: was FirstName
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(global.Config.Security.Jwt.Secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return tokenString, nil
}

func (t *tokenImplHandler) validateToken(tokenString, expectedType string) (*dtos.TokenClaims, error) {
	// Guard clause: validate input
	if tokenString == "" {
		return nil, fmt.Errorf("token string cannot be empty")
	}
	if expectedType == "" {
		return nil, fmt.Errorf("expected type cannot be empty")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(global.Config.Security.Jwt.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Check token type
	tokenType, ok := claims["tokenType"].(string)
	if !ok || tokenType != expectedType {
		return nil, fmt.Errorf("invalid token type: expected %s, got %s", expectedType, tokenType)
	}

	// Extract claims with proper error handling
	userID, ok := claims["userId"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid user ID in token")
	}

	username, ok := claims["username"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid username in token")
	}

	iat, ok := claims["iat"].(float64)
	if !ok {
		return nil, fmt.Errorf("invalid issued at in token")
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return nil, fmt.Errorf("invalid expires at in token")
	}

	email, ok := claims["email"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid email in token")
	}

	givenName, ok := claims["givenName"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid givenName in token")
	}

	familyName, ok := claims["familyName"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid familyName in token")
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

func (t *tokenImplHandler) storeRefreshToken(ctx context.Context, userID, refreshToken string) error {
	// Guard clause: validate input
	if userID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}
	if refreshToken == "" {
		return fmt.Errorf("refresh token cannot be empty")
	}

	key := t.getUserRTKey(userID)
	if err := global.Rdb.SAdd(ctx, key, refreshToken).Err(); err != nil {
		return fmt.Errorf("failed to add refresh token to set: %w", err)
	}

	expiration, err := time.ParseDuration(global.Config.Security.Jwt.RtExpiration)
	if err != nil {
		t.logger.Error("failed to parse refresh token expiration", "error", err)
		return nil // Continue without expiration
	}

	if err := global.Rdb.Expire(ctx, key, expiration).Err(); err != nil {
		t.logger.Error("failed to set expiration on refresh token key", "error", err)
	}

	return nil
}

func (t *tokenImplHandler) blacklistToken(ctx context.Context, token string) error {
	// Guard clause: validate input
	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	tokenStr, _, err := new(jwt.Parser).ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return fmt.Errorf("failed to parse unverified token: %w", err)
	}

	claims, ok := tokenStr.Claims.(jwt.MapClaims)
	if !ok {
		return fmt.Errorf("invalid claims")
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return fmt.Errorf("no exp claim")
	}

	expiresAt := time.Unix(int64(exp), 0)
	ttl := time.Until(expiresAt)

	if ttl <= 0 {
		return nil // Token already expired
	}

	key := t.getBlacklistKey(token)
	if err := global.Rdb.Set(ctx, key, "1", ttl).Err(); err != nil {
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	return nil
}

func (t *tokenImplHandler) isTokenBlacklisted(ctx context.Context, token string) bool {
	// Guard clause: validate input
	if token == "" {
		return false
	}

	key := t.getBlacklistKey(token)
	exists, err := global.Rdb.Exists(ctx, key).Result()
	if err != nil {
		t.logger.Error("failed to check if token is blacklisted", "error", err)
		return false
	}
	return exists > 0
}

func (t *tokenImplHandler) blacklistUserRefreshTokens(ctx context.Context, userID string) error {
	// Guard clause: validate input
	if userID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	key := t.getUserRTKey(userID)
	tokens, err := global.Rdb.SMembers(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("failed to get user refresh tokens: %w", err)
	}

	// Use errgroup for concurrent token blacklisting
	g, gCtx := errgroup.WithContext(ctx)

	for _, token := range tokens {
		token := token // Create local copy for goroutine
		g.Go(func() error {
			defer func() {
				if r := recover(); r != nil {
					t.logger.Error("panic in token blacklisting during user cleanup", "error", r)
				}
			}()
			if err := t.blacklistToken(gCtx, token); err != nil {
				t.logger.Error("failed to blacklist token during user cleanup", "error", err)
				// Continue with other tokens even if one fails
			}
			return nil
		})
	}

	// Wait for all blacklisting operations to complete
	_ = g.Wait() // Ignore errors as we want to continue with cleanup

	if err := global.Rdb.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete user refresh token set: %w", err)
	}

	return nil
}

func (t *tokenImplHandler) getExistingValidTokens(ctx context.Context, userID string) (*dtos.TokenResponseDTO, error) {
	// Guard clause: validate input
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	key := t.getUserTMKey(userID)
	mapping, err := global.Rdb.HGetAll(ctx, key).Result()
	if err != nil || len(mapping) == 0 {
		return nil, fmt.Errorf("no existing tokens found")
	}

	accessToken := mapping[AccessTokenKey]
	refreshToken := mapping[RefreshTokenKey]

	// Validate access token
	accessValidation, err := t.ValidateAccessToken(ctx, accessToken)
	if err != nil || !accessValidation.Valid {
		return nil, fmt.Errorf("access token invalid or expired")
	}

	// Validate refresh token
	_, err = t.validateToken(refreshToken, RefreshTokenType)
	if err != nil {
		return nil, fmt.Errorf("refresh token invalid or expired: %w", err)
	}

	if t.isTokenBlacklisted(ctx, refreshToken) {
		return nil, fmt.Errorf("refresh token is blacklisted")
	}

	// Fetch user info
	user, err := t.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}

	return &dtos.TokenResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    BearerTokenType,
		ExpiresIn:    int64(time.Until(accessValidation.ExpiresAt).Seconds()),
		User:         user,
		Email:        user.Email,
		GivenName:    user.FirstName,
		FamilyName:   user.LastName,
	}, nil
}

func (t *tokenImplHandler) storeTokenMapping(ctx context.Context, userID, accessToken, refreshToken string) error {
	// Guard clause: validate input
	if userID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}
	if accessToken == "" {
		return fmt.Errorf("access token cannot be empty")
	}
	if refreshToken == "" {
		return fmt.Errorf("refresh token cannot be empty")
	}

	key := t.getUserTMKey(userID)
	data := map[string]interface{}{
		AccessTokenKey:  accessToken,
		RefreshTokenKey: refreshToken,
	}
	if err := global.Rdb.HSet(ctx, key, data).Err(); err != nil {
		return fmt.Errorf("failed to store token mapping: %w", err)
	}

	expiration, err := time.ParseDuration(global.Config.Security.Jwt.RtExpiration)
	if err != nil {
		t.logger.Error("failed to parse refresh token expiration for mapping", "error", err)
		return nil // Continue without expiration
	}

	if err := global.Rdb.Expire(ctx, key, expiration).Err(); err != nil {
		t.logger.Error("failed to set expiration on token mapping key", "error", err)
	}

	return nil
}

func (t *tokenImplHandler) clearTokenMapping(ctx context.Context, userID string) error {
	// Guard clause: validate input
	if userID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	key := t.getUserTMKey(userID)
	if err := global.Rdb.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to clear token mapping: %w", err)
	}
	return nil
}

func (t *tokenImplHandler) getTokenHash(token string) string {
	// Guard clause: validate input
	if token == "" {
		return ""
	}

	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (t *tokenImplHandler) getBlacklistKey(token string) string {
	// Use strings.Builder for efficient string concatenation
	var sb strings.Builder
	sb.Grow(len(BlacklistKeyPrefix) + 64) // Pre-allocate approximate capacity
	sb.WriteString(BlacklistKeyPrefix)
	sb.WriteString(t.getTokenHash(token))
	return sb.String()
}

func (t *tokenImplHandler) getUserRTKey(userID string) string {
	return fmt.Sprintf(UserRTKeyPattern, userID)
}

func (t *tokenImplHandler) getUserTMKey(userID string) string {
	return fmt.Sprintf(UserTMKeyPattern, userID)
}
