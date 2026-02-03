package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type PermissionRepository interface {
	FindAll(ctx context.Context) ([]model.Permission, error)
	FindBySlug(ctx context.Context, slug string) (*model.Permission, error)
	Create(ctx context.Context, permission *model.Permission) error
	Update(ctx context.Context, permission *model.Permission) error
	Delete(ctx context.Context, id string) error
	FindWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.Permission, error)
	FindByID(ctx context.Context, id string) (*model.Permission, error)
	Count(ctx context.Context, filter bson.M) (int64, error)
}

type permissionRepository struct {
	coll *mongo.Collection
}

func NewPermissionRepository(db *mongo.Database) PermissionRepository {
	return &permissionRepository{
		coll: db.Collection("permissions"),
	}
}

func (r *permissionRepository) FindAll(ctx context.Context) ([]model.Permission, error) {
	var permissions []model.Permission
	cursor, err := r.coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	if err = cursor.All(ctx, &permissions); err != nil {
		return nil, err
	}
	return permissions, nil
}

func (r *permissionRepository) FindBySlug(ctx context.Context, slug string) (*model.Permission, error) {
	var permission model.Permission
	err := r.coll.FindOne(ctx, bson.M{"slug": slug}).Decode(&permission)
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) Create(ctx context.Context, permission *model.Permission) error {
	_, err := r.coll.InsertOne(ctx, permission)
	return err
}

func (r *permissionRepository) Update(ctx context.Context, permission *model.Permission) error {
	filter := bson.M{"_id": permission.ID}
	update := bson.M{"$set": permission}
	_, err := r.coll.UpdateOne(ctx, filter, update)
	return err
}

func (r *permissionRepository) Delete(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	_, err = r.coll.DeleteOne(ctx, bson.M{"_id": oid})
	return err
}

func (r *permissionRepository) FindWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.Permission, error) {
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	var permissions []model.Permission
	if err = cursor.All(ctx, &permissions); err != nil {
		return nil, err
	}
	return permissions, nil
}

func (r *permissionRepository) FindByID(ctx context.Context, id string) (*model.Permission, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	var permission model.Permission
	err = r.coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&permission)
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) Count(ctx context.Context, filter bson.M) (int64, error) {
	return r.coll.CountDocuments(ctx, filter)
}
