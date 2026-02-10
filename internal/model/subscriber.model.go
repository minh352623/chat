package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Subscriber struct {
	ID                  bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID              string        `bson:"user_id" json:"user_id"`
	CreatedAt           time.Time     `bson:"created_at" json:"created_at"`
	Age                 int           `bson:"age" json:"age"`
	Gender              string        `bson:"gender" json:"gender"`
	Language            string        `bson:"language" json:"language"`
	AvgDailyWatchTimeMs int64         `bson:"avg_daily_watch_time_ms" json:"avg_daily_watch_time_ms"`
	DeviceType          string        `bson:"device_type" json:"device_type"`
	PreferredCreators   []string      `bson:"preferred_creators" json:"preferred_creators"`
	Region              string        `bson:"region" json:"region"`
	UpdatedAt           time.Time     `bson:"updated_at" json:"updated_at"`
}

type CreateSubscriberArgs struct {
	UserID              string   `json:"user_id" binding:"required"`
	Age                 int      `json:"age" binding:"required"`
	Gender              string   `json:"gender" binding:"required"`
	Language            string   `json:"language" binding:"required"`
	AvgDailyWatchTimeMs int64    `json:"avg_daily_watch_time_ms" binding:"required"`
	DeviceType          string   `json:"device_type" binding:"required"`
	PreferredCreators   []string `json:"preferred_creators"`
	Region              string   `json:"region" binding:"required"`
}

type UpdateSubscriberArgs struct {
	Age                 *int      `json:"age,omitempty"`
	Gender              *string   `json:"gender,omitempty"`
	Language            *string   `json:"language,omitempty"`
	AvgDailyWatchTimeMs *int64    `json:"avg_daily_watch_time_ms,omitempty"`
	DeviceType          *string   `json:"device_type,omitempty"`
	PreferredCreators   *[]string `json:"preferred_creators,omitempty"`
	Region              *string   `json:"region,omitempty"`
}

type SubscriberPaginationParams struct {
	PaginationRequest
	UserID  *string `form:"user_id,omitempty"`
	Gender  *string `form:"gender,omitempty"`
	Region  *string `form:"region,omitempty"`
	Device  *string `form:"device_type,omitempty"`
	SortBy  *string `form:"sort_by,omitempty"`
	SortDir *string `form:"sort_dir,omitempty"`
}

type SubscriberPaginationResponse struct {
	PaginationResponse
	Data []Subscriber `json:"data"`
}

type SubscriberFilters struct {
	UserID     *string `bson:"user_id,omitempty" json:"user_id,omitempty"`
	Gender     *string `bson:"gender,omitempty" json:"gender,omitempty"`
	Language   *string `bson:"language,omitempty" json:"language,omitempty"`
	Region     *string `bson:"region,omitempty" json:"region,omitempty"`
	DeviceType *string `bson:"device_type,omitempty" json:"device_type,omitempty"`
	AgeRange   struct {
		Min *int `bson:"min,omitempty" json:"min,omitempty"`
		Max *int `bson:"max,omitempty" json:"max,omitempty"`
	} `bson:"age_range,omitempty" json:"age_range,omitempty"`
}

type SubscriberStatistic struct {
	TotalUsers             int64            `json:"total_users"`
	GenderDistribution     map[string]int64 `json:"gender_distribution"`
	LanguageDistribution   map[string]int64 `json:"language_distribution"`
	RegionDistribution     map[string]int64 `json:"region_distribution"`
	DeviceTypeDistribution map[string]int64 `json:"device_type_distribution"`
	AvgAge                 float64          `json:"avg_age"`
	AvgDailyWatchTime      float64          `json:"avg_daily_watch_time_ms"`
	TopPreferredCreators   []string         `json:"top_preferred_creators"`
	LastUpdated            time.Time        `json:"last_updated"`
}
