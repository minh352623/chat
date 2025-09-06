package repo

import (
	"context"
	"ecom/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ChannelCollection = "channels"
)

type IChannelRepository interface {
	CreateChannel(ctx context.Context, channel *model.Channel) (*mongo.InsertOneResult, error)
	SaveChannels(ctx context.Context, channels *[]model.Channel) (*mongo.InsertManyResult, error)
	ActiveChannel(ctx context.Context, channelSlug string, active bool) (*mongo.UpdateResult, error)
	UpdateChannel(ctx context.Context, channel *model.Channel) (*mongo.UpdateResult, error)
	UpdateChannels(ctx context.Context, channels *[]model.Channel) (*mongo.UpdateResult, error)
	GetChannelBySlug(ctx context.Context, slug string) (*model.Channel, error)
	GetPaginatedChannels(ctx context.Context, page int, limit int, search string) (*[]model.Channel, error)
	CountChannels(ctx context.Context) (int64, error)
	GetAllChannelsActive(ctx context.Context) (*[]model.Channel, error)
	GetChanelFirst(ctx context.Context) (*model.Channel, error)
}

type channelRepository struct {
	db *mongo.Database
}

func NewChannelRepository(db *mongo.Database) IChannelRepository {
	return &channelRepository{db: db}
}

func (r *channelRepository) ActiveChannel(ctx context.Context, channelSlug string, active bool) (*mongo.UpdateResult, error) {
	return r.db.Collection(ChannelCollection).UpdateOne(ctx, bson.M{"channel_slug": channelSlug}, bson.M{"$set": bson.M{"active": active}})
}

func (r *channelRepository) UpdateChannels(ctx context.Context, channels *[]model.Channel) (*mongo.UpdateResult, error) {
	ids := make([]string, len(*channels))
	for i, channel := range *channels {
		ids[i] = channel.ID
	}
	return r.db.Collection(ChannelCollection).UpdateMany(ctx, bson.M{"_id": bson.M{"$in": ids}}, bson.M{"$set": channels})
}

func (r *channelRepository) UpdateChannel(ctx context.Context, channel *model.Channel) (*mongo.UpdateResult, error) {
	return r.db.Collection(ChannelCollection).UpdateOne(ctx, bson.M{"channel_slug": channel.ChannelSlug}, bson.M{"$set": channel})
}

func (r *channelRepository) CreateChannel(ctx context.Context, channel *model.Channel) (*mongo.InsertOneResult, error) {
	return r.db.Collection(ChannelCollection).InsertOne(ctx, channel)
}

func (r *channelRepository) SaveChannels(ctx context.Context, channels *[]model.Channel) (*mongo.InsertManyResult, error) {
	return r.db.Collection(ChannelCollection).InsertMany(ctx, *channels)
}

func (r *channelRepository) GetChannelBySlug(ctx context.Context, slug string) (*model.Channel, error) {
	var channel model.Channel
	err := r.db.Collection(ChannelCollection).FindOne(ctx, bson.M{"channel_slug": slug}).Decode(&channel)
	if err != nil {
		return nil, err
	}
	return &channel, nil
}
func (r *channelRepository) GetPaginatedChannels(ctx context.Context, page int, limit int, search string) (*[]model.Channel, error) {
	cursor, err := r.db.Collection(ChannelCollection).Find(ctx, bson.M{"name": bson.M{"$regex": search, "$options": "i"}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var channels []model.Channel
	if err := cursor.All(ctx, &channels); err != nil {
		return nil, err
	}
	return &channels, nil
}

func (r *channelRepository) CountChannels(ctx context.Context) (int64, error) {
	return r.db.Collection(ChannelCollection).CountDocuments(ctx, bson.M{})
}

func (r *channelRepository) GetAllChannelsActive(ctx context.Context) (*[]model.Channel, error) {
	var channels []model.Channel
	cursor, err := r.db.Collection(ChannelCollection).Find(ctx, bson.M{"active": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	if err := cursor.All(ctx, &channels); err != nil {
		return nil, err
	}
	return &channels, nil
}

func (r *channelRepository) GetChanelFirst(ctx context.Context) (*model.Channel, error) {
	var channel model.Channel
	err := r.db.Collection(ChannelCollection).FindOne(ctx, bson.M{}).Decode(&channel)
	if err != nil {
		return nil, err
	}
	return &channel, nil
}
