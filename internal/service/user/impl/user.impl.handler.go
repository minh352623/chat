package impl

import (
	"context"
	"ecom/global"
	"ecom/internal/service/peertube"
	"errors"
	"regexp"
	"time"

	"ecom/internal/httpclient"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/user"
	"ecom/internal/service/user/dtos"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type userImplHandler struct {
	mdb            *mongo.Client
	peertubeClient *httpclient.PeerTubeClient
	userRepo       repo.IUserRepository
}

func NewUserImplHandler() user.IUserHandler {
	db := global.MongoDB.Database(global.Config.MongoDB.DBName)
	return &userImplHandler{
		mdb:            global.MongoDB,
		peertubeClient: httpclient.NewPeerTubeClient(),
		userRepo:       repo.NewUserRepository(db),
	}
}

func (h *userImplHandler) Register(ctx context.Context, req *dtos.RegisterDTO) (*dtos.UserBaseInfo, error) {
	// Validate email format
	if !isValidEmail(req.Email) {
		return nil, errors.New("invalid email format")
	}

	// Check if username already exists
	existingUser, err := h.userRepo.FindByUsername(ctx, req.Username)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		global.Logger.Error("Failed to check existing username", zap.Error(err))
		return nil, errors.New("database error")
	}
	if existingUser != nil {
		return nil, errors.New("username already exists")
	}

	// Check if email already exists
	existingEmailUser, err := h.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		global.Logger.Error("Failed to check existing email", zap.Error(err))
		return nil, errors.New("database error")
	}
	if existingEmailUser != nil {
		if existingEmailUser.IsDeleted {
			return nil, errors.New("email exists but userArgs is deleted")
		}
		return nil, errors.New("email already exists")
	}

	// Encrypt password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		global.Logger.Error("Failed to hash password", zap.Error(err))
		return nil, errors.New("failed to process password")
	}

	// Create userArgs
	userArgs := &dtos.UserBaseInfo{
		ID:        uuid.NewString(),
		Username:  req.Username,
		Password:  string(hashedPassword),
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsDeleted: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Provider:  &req.Provider,
	}

	if req.Gender != nil {
		userArgs.Gender = *req.Gender
	}

	err = h.userRepo.Create(ctx, userArgs)
	if err != nil {
		global.Logger.Error("Failed to create userArgs", zap.Error(err))
		return nil, errors.New("failed to create userArgs")
	}

	// Create PeerTube userArgs
	peertubeUserReq := model.JwtPayloadKc{
		FamilyName: userArgs.FirstName,
		GivenName:  userArgs.LastName,
		Email:      userArgs.Email,
		Sub:        uuid.MustParse(userArgs.ID),
	}

	_, err = peertube.PeerTubeService().GetOrCreatePeerTubeUser(ctx, peertubeUserReq)
	if err != nil {
		global.Logger.Error("Failed to create PeerTube userArgs", zap.Error(err))
	} else {
		global.Logger.Info("PeerTube userArgs created successfully")
	}

	global.Logger.Info("User created successfully")
	return userArgs, nil
}

func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	regex := regexp.MustCompile(pattern)
	return regex.MatchString(email)
}
