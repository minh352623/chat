package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type RoleRepository interface {
	FindAll(ctx context.Context) ([]model.Role, error)
	FindByID(ctx context.Context, id string) (*model.Role, error)
	Create(ctx context.Context, role *model.Role) error
	Update(ctx context.Context, role *model.Role) error
	Delete(ctx context.Context, id string) error
	FindWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.Role, error)
	Count(ctx context.Context, filter bson.M) (int64, error)

	FindUserRoles(ctx context.Context, userID string) ([]model.UserRole, error)
	FindUserRole(ctx context.Context, userID, roleID string) (*model.UserRole, error)
	AssignRoleToUser(ctx context.Context, userRole *model.UserRole) error
	RemoveRoleFromUser(ctx context.Context, userID, roleID string) error
	GetPermissionsByRoleIDs(ctx context.Context, roleIDs []string) ([]model.Role, error)
	FindBySlug(ctx context.Context, slug string) (*model.Role, error)
}

type roleRepository struct {
	roleColl     *mongo.Collection
	userRoleColl *mongo.Collection
}

func NewRoleRepository(db *mongo.Database) RoleRepository {
	return &roleRepository{
		roleColl:     db.Collection("roles"),
		userRoleColl: db.Collection("user_roles"),
	}
}

func (r *roleRepository) FindAll(ctx context.Context) ([]model.Role, error) {
	var roles []model.Role
	cursor, err := r.roleColl.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	if err = cursor.All(ctx, &roles); err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *roleRepository) FindByID(ctx context.Context, id string) (*model.Role, error) {
	var role model.Role
	err := r.roleColl.FindOne(ctx, bson.M{"_id": id}).Decode(&role)
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) Create(ctx context.Context, role *model.Role) error {
	_, err := r.roleColl.InsertOne(ctx, role)
	return err
}

func (r *roleRepository) Update(ctx context.Context, role *model.Role) error {
	filter := bson.M{"_id": role.ID}
	update := bson.M{"$set": role}
	_, err := r.roleColl.UpdateOne(ctx, filter, update)
	return err
}

func (r *roleRepository) Delete(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = r.roleColl.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}

func (r *roleRepository) FindWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.Role, error) {
	cursor, err := r.roleColl.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	var roles []model.Role
	if err = cursor.All(ctx, &roles); err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *roleRepository) Count(ctx context.Context, filter bson.M) (int64, error) {
	return r.roleColl.CountDocuments(ctx, filter)
}

func (r *roleRepository) FindUserRoles(ctx context.Context, userID string) ([]model.UserRole, error) {
	var userRoles []model.UserRole
	cursor, err := r.userRoleColl.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	if err = cursor.All(ctx, &userRoles); err != nil {
		return nil, err
	}
	return userRoles, nil
}

func (r *roleRepository) FindUserRole(ctx context.Context, userID, roleID string) (*model.UserRole, error) {
	var userRole model.UserRole
	err := r.userRoleColl.FindOne(ctx, bson.M{"user_id": userID, "role_id": roleID}).Decode(&userRole)
	if err != nil {
		return nil, err
	}
	return &userRole, nil
}

func (r *roleRepository) AssignRoleToUser(ctx context.Context, userRole *model.UserRole) error {
	_, err := r.userRoleColl.InsertOne(ctx, userRole)
	return err
}

func (r *roleRepository) RemoveRoleFromUser(ctx context.Context, userID, roleID string) error {
	_, err := r.userRoleColl.DeleteOne(ctx, bson.M{"user_id": userID, "role_id": roleID})
	return err
}

func (r *roleRepository) GetPermissionsByRoleIDs(ctx context.Context, roleIDs []string) ([]model.Role, error) {
	var roles []model.Role
	filter := bson.M{
		"_id": bson.M{"$in": roleIDs},
	}
	cursor, err := r.roleColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	if err = cursor.All(ctx, &roles); err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *roleRepository) FindBySlug(ctx context.Context, slug string) (*model.Role, error) {
	var role model.Role
	err := r.roleColl.FindOne(ctx, bson.M{"slug": slug}).Decode(&role)
	if err != nil {
		return nil, err
	}
	return &role, nil
}
