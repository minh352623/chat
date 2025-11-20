package repo

import (
	"context"
	"ecom/internal/model"
	"ecom/internal/service/reels"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	reelCollection               = "posts"
	reelApprovedStatusCollection = "reels_approved_status"
)

type IReelRepository interface {
	CountWithFilter(ctx context.Context, filter bson.M) (int64, error)
	NewApprovedReelRecord(ctx context.Context, args model.ApprovedReelsBaseInfo) (model.ApprovedReelsBaseInfo, error)
	UpdateOneByID(ctx context.Context, reelArgs model.ReelBaseInfo) error
	FindOneByID(ctx context.Context, reelID bson.ObjectID, filter *bson.M) (model.ReelBaseInfo, error)
	GetTotalComments(ctx context.Context, reelID bson.ObjectID) (int64, error)
	NewReel(ctx context.Context, reelInfo model.ReelBaseInfo) error
	FindManyWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error)
}

type reelRepository struct {
	db *mongo.Database
}

const (
	DefaultLimit  = 10
	DefaultSort   = "created_at"
	DefaultSorted = model.ReelSortedDESC
)

func NewReelRepo(db *mongo.Database) IReelRepository {
	return &reelRepository{
		db: db,
	}
}

func (reel *reelRepository) CountWithFilter(ctx context.Context, filter bson.M) (int64, error) {
	count, err := reel.db.Collection(reelCollection).CountDocuments(ctx, filter)
	if err != nil {
		return 0, nil
	}

	return count, nil
}

func (reel *reelRepository) NewApprovedReelRecord(ctx context.Context, args model.ApprovedReelsBaseInfo) (model.ApprovedReelsBaseInfo, error) {
	_, err := reel.db.Collection(reelApprovedStatusCollection).InsertOne(ctx, args)
	if err != nil {
		return model.ApprovedReelsBaseInfo{}, nil
	}

	return args, nil
}

func (reel *reelRepository) FindOneByID(ctx context.Context, reelID bson.ObjectID, filter *bson.M) (model.ReelBaseInfo, error) {
	reelBaseInfo := model.ReelBaseInfo{}
	err := reel.db.Collection(reelCollection).FindOne(ctx, bson.M{"$and": []bson.M{
		bson.M{"_id": reelID},
		*filter,
	}}).Decode(&reelBaseInfo)

	return reelBaseInfo, err
}

func (reel *reelRepository) UpdateOneByID(ctx context.Context, reelArgs model.ReelBaseInfo) error {
	_, err := reel.db.Collection(reelCollection).UpdateOne(ctx, bson.M{"_id": reelArgs.ID}, bson.M{"$set": reelArgs})
	return err
}

func (reel *reelRepository) GetTotalComments(ctx context.Context, reelID bson.ObjectID) (int64, error) {
	count, err := reel.db.Collection(commentCollection).CountDocuments(ctx, bson.M{"post_id": reelID})
	if err == nil {
		_ = reels.ReelCacheService().CacheTotalComments(ctx, reelID.Hex(), count)
	}
	return count, nil
}

func (reel *reelRepository) NewReel(ctx context.Context, reelInfo model.ReelBaseInfo) error {
	if reelInfo.ID.IsZero() {
		reelInfo.ID = bson.NewObjectID()
	}

	if reelInfo.Media == nil {
		reelInfo.Media = []model.Media{}
	}

	if reelInfo.Tags == nil {
		reelInfo.Tags = []string{}
	}

	reelInfo.ApprovingStatus = model.ReelApprovingStatusPending

	_, err := reel.db.Collection(reelCollection).InsertOne(ctx, reelInfo)

	return err
}

func (reel *reelRepository) FindManyWithCursor(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReelBaseInfo, error) {
	cursor, err := reel.db.Collection(reelCollection).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var listReels []model.ReelBaseInfo
	if err := cursor.All(ctx, &listReels); err != nil {
		return nil, err
	}

	return listReels, nil
}
