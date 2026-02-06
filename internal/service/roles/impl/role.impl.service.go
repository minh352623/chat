package impl

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/repo"
	"ecom/internal/service/roles"
	"ecom/pkg/pagination"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type roleImplService struct {
	roleRepo repo.RoleRepository
}

func NewRoleImplService(roleRepo repo.RoleRepository) roles.IRoleService {
	return &roleImplService{
		roleRepo: roleRepo,
	}
}

func (s *roleImplService) GetRolesWithCursor(ctx context.Context, params model.CursorParams) (*model.RoleCursorResponse, error) {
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

	roles, err := s.roleRepo.FindWithCursor(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	hasNext := len(roles) > limit
	if hasNext {
		roles = roles[:limit]
	}

	// Generate next cursor
	var nextCursor string
	if hasNext && len(roles) > 0 {
		lastItem := roles[len(roles)-1]
		// Convert String ID to ObjectID for CursorInfo
		oid, _ := bson.ObjectIDFromHex(lastItem.ID)
		cursorInfo := pagination.CursorInfo{
			ID:        oid,
			CreatedAt: lastItem.CreatedAt,
		}
		nextCursor, _ = pagination.EncodeCursor(cursorInfo)
	}

	total, _ := s.roleRepo.Count(ctx, bson.M{})

	return &model.RoleCursorResponse{
		Roles:      roles,
		Total:      total,
		HasNext:    hasNext,
		NextCursor: nextCursor,
		Limit:      limit,
	}, nil
}

func (s *roleImplService) CreateRole(ctx context.Context, req model.CreateRoleRequest) error {
	existing, _ := s.roleRepo.FindBySlug(ctx, req.Slug)
	if existing != nil {
		return errors.New("role slug already exists")
	}

	role := &model.Role{
		ID:          bson.NewObjectID().Hex(),
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Permissions: req.Permissions,
		IsSystem:    false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return s.roleRepo.Create(ctx, role)
}

func (s *roleImplService) UpdateRole(ctx context.Context, id string, req model.UpdateRoleRequest) error {
	role, err := s.roleRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	role.UpdatedAt = time.Now()
	if req.Name != "" {
		role.Name = req.Name
	}
	if req.Slug != "" {
		role.Slug = req.Slug
	}
	if req.Description != "" {
		role.Description = req.Description
	}
	if req.Permissions != nil {
		role.Permissions = req.Permissions
	}

	return s.roleRepo.Update(ctx, role)
}

func (s *roleImplService) DeleteRole(ctx context.Context, id string) error {
	role, err := s.roleRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if role.IsSystem {
		return errors.New("system role cannot be deleted")
	}

	return s.roleRepo.Delete(ctx, id)
}

func (s *roleImplService) AssignRole(ctx context.Context, userID, roleID string) error {
	existing, _ := s.roleRepo.FindUserRole(ctx, userID, roleID)
	if existing != nil {
		return errors.New("role already assigned to user")
	}

	userRole := &model.UserRole{
		ID:        bson.NewObjectID(),
		UserID:    userID,
		RoleID:    roleID,
		CreatedAt: time.Now(),
	}
	return s.roleRepo.AssignRoleToUser(ctx, userRole)
}

func (s *roleImplService) RevokeRole(ctx context.Context, userID, roleID string) error {
	return s.roleRepo.RemoveRoleFromUser(ctx, userID, roleID)
}

func (s *roleImplService) GetUserRoles(ctx context.Context, userID string) ([]model.Role, error) {
	userRoles, err := s.roleRepo.FindUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}

	var roleIDs []string
	for _, ur := range userRoles {
		roleIDs = append(roleIDs, ur.RoleID)
	}

	if len(roleIDs) == 0 {
		return []model.Role{}, nil
	}

	return s.roleRepo.GetPermissionsByRoleIDs(ctx, roleIDs)
}
