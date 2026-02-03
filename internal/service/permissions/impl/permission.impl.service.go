package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/permissions"
	"ecom/pkg/pagination"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type permissionImplService struct {
	permissionRepo repo.PermissionRepository
}

func NewPermissionImplService(permissionRepo repo.PermissionRepository) permissions.IPermissionService {
	return &permissionImplService{
		permissionRepo: permissionRepo,
	}
}

func (s *permissionImplService) GetPermissionsWithCursor(ctx context.Context, params model.CursorParams) (*model.PermissionCursorResponse, error) {
	limit := 20
	if params.Limit != nil {
		limit = *params.Limit
	}

	filter := bson.M{}

	if params.Cursor != nil && *params.Cursor != "" {
		cursorInfo, err := pagination.DecodeCursor(*params.Cursor)
		if err == nil && cursorInfo != nil {
			filter["created_at"] = bson.M{"$lt": cursorInfo.CreatedAt}
		}
	}

	opts := options.Find().SetLimit(int64(limit + 1))
	opts.SetSort(bson.M{"created_at": -1}) // Default DESC

	permissions, err := s.permissionRepo.FindWithCursor(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	hasNext := len(permissions) > limit
	if hasNext {
		permissions = permissions[:limit]
	}

	// Generate next cursor
	var nextCursor string
	if hasNext && len(permissions) > 0 {
		lastItem := permissions[len(permissions)-1]
		// Convert String ID to ObjectID for CursorInfo
		oid, _ := bson.ObjectIDFromHex(lastItem.ID)
		cursorInfo := pagination.CursorInfo{
			ID:        oid,
			CreatedAt: lastItem.CreatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	total, _ := s.permissionRepo.Count(ctx, bson.M{})

	return &model.PermissionCursorResponse{
		Permissions: permissions,
		Total:       total,
		HasNext:     hasNext,
		NextCursor:  nextCursor,
		Limit:       limit,
	}, nil
}

func (s *permissionImplService) CreatePermission(ctx context.Context, req model.CreatePermissionRequest) error {
	existing, _ := s.permissionRepo.FindBySlug(ctx, req.Slug)
	if existing != nil {
		return errors.New("permission slug already exists")
	}

	permission := &model.Permission{
		ID:          bson.NewObjectID().Hex(),
		Slug:        req.Slug,
		Name:        req.Name,
		Description: req.Description,
		Module:      req.Module,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return s.permissionRepo.Create(ctx, permission)
}

func (s *permissionImplService) UpdatePermission(ctx context.Context, id string, req model.UpdatePermissionRequest) error {
	permission, err := s.permissionRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	permission.UpdatedAt = time.Now()
	if req.Slug != "" {
		permission.Slug = req.Slug
	}
	if req.Name != "" {
		permission.Name = req.Name
	}
	if req.Description != "" {
		permission.Description = req.Description
	}
	if req.Module != "" {
		permission.Module = req.Module
	}

	return s.permissionRepo.Update(ctx, permission)
}

func (s *permissionImplService) DeletePermission(ctx context.Context, id string) error {
	return s.permissionRepo.Delete(ctx, id)
}

func (s *permissionImplService) GetPermissionBySlug(ctx context.Context, slug string) (*model.Permission, error) {
	return s.permissionRepo.FindBySlug(ctx, slug)
}
