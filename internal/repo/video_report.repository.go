package repo

import (
  "context"
  "ecom/internal/model"
  "encoding/base64"
  "encoding/json"
  "fmt"
  "time"

  "ecom/internal/service/redis"

  "go.mongodb.org/mongo-driver/v2/bson"
  "go.mongodb.org/mongo-driver/v2/mongo"
  "go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
  reportReasonCollection = "report_reasons"
  videoReportCollection  = "video_reports"
)

type IVideoReportRepository interface {
  // Report Reasons
  CreateReportReason(ctx context.Context, reason model.ReportReason) (model.ReportReason, error)
  UpdateReportReason(ctx context.Context, reasonID bson.ObjectID, update bson.M) error
  DeleteReportReason(ctx context.Context, reasonID bson.ObjectID) error
  FindReportReasonByID(ctx context.Context, reasonID bson.ObjectID) (model.ReportReason, error)
  FindReportReasons(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReportReason, error)
  CountReportReasons(ctx context.Context, filter bson.M) (int64, error)
  GetReportReasonsWithCursor(ctx context.Context, params model.ReportReasonCursorParams) (*model.ReportReasonCursorResponse, error)

  // Video Reports
  CreateVideoReport(ctx context.Context, report model.VideoReport) (model.VideoReport, error)
  UpdateVideoReport(ctx context.Context, reportID bson.ObjectID, update bson.M) error
  DeleteVideoReport(ctx context.Context, reportID bson.ObjectID) error
  FindVideoReportByID(ctx context.Context, reportID bson.ObjectID) (model.VideoReport, error)
  FindVideoReports(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.VideoReport, error)
  CountVideoReports(ctx context.Context, filter bson.M) (int64, error)
  FindVideoReportsByVideoID(ctx context.Context, videoID string) ([]model.VideoReport, error)

  // Aggregation with Cursor
  GetReportedVideosGroupedWithCursor(ctx context.Context, params model.ReportedVideosGroupPaginationParams) (*model.ReportedVideosGroupCursorResponse, error)

  // Video Hidden Status
  UpdateVideoHiddenStatus(ctx context.Context, videoID string, isHidden bool) error
  UpdateMultipleVideosHiddenStatus(ctx context.Context, videoIDs []string, isHidden bool) ([]model.UpdateVideoHiddenStatusResponse, error)

  // Update Report Status
  UpdateVideoReportStatus(ctx context.Context, reportID bson.ObjectID, status model.ReportStatus) error
  UpdateMultipleReportsStatus(ctx context.Context, reportIDs []string, status model.ReportStatus) (*model.MarkReportsReviewedResponse, error)
  UpdateReportStatusByVideoIDs(ctx context.Context, videoIDs []string, status model.ReportStatus) error

  // Statistics
  CountVideoReportsByStatus(ctx context.Context, status model.ReportStatus, startDate, endDate *time.Time) (int64, error)
}

type videoReportRepository struct {
  db       *mongo.Database
  reelRepo IReelRepository
}

func NewVideoReportRepository(db *mongo.Database) IVideoReportRepository {
  userRepo := NewUserRepository(db)
  return &videoReportRepository{
    db:       db,
    reelRepo: NewReelRepo(db, userRepo, redis.RedisService()),
  }
}

// Report Reasons Implementation

func (r *videoReportRepository) CreateReportReason(ctx context.Context, reason model.ReportReason) (model.ReportReason, error) {
  reason.ID = bson.NewObjectID()
  reason.CreatedAt = time.Now()
  reason.UpdatedAt = time.Now()
  reason.IsActive = true

  _, err := r.db.Collection(reportReasonCollection).InsertOne(ctx, reason)
  if err != nil {
    return model.ReportReason{}, err
  }
  return reason, nil
}

func (r *videoReportRepository) UpdateReportReason(ctx context.Context, reasonID bson.ObjectID, update bson.M) error {
  update["updated_at"] = time.Now()
  result, err := r.db.Collection(reportReasonCollection).UpdateOne(
    ctx,
    bson.M{"_id": reasonID},
    bson.M{"$set": update},
  )
  if err != nil {
    return err
  }
  if result.MatchedCount == 0 {
    return mongo.ErrNoDocuments
  }
  return nil
}

func (r *videoReportRepository) DeleteReportReason(ctx context.Context, reasonID bson.ObjectID) error {
  result, err := r.db.Collection(reportReasonCollection).DeleteOne(ctx, bson.M{"_id": reasonID})
  if err != nil {
    return err
  }
  if result.DeletedCount == 0 {
    return mongo.ErrNoDocuments
  }
  return nil
}

func (r *videoReportRepository) FindReportReasonByID(ctx context.Context, reasonID bson.ObjectID) (model.ReportReason, error) {
  var reason model.ReportReason
  err := r.db.Collection(reportReasonCollection).FindOne(ctx, bson.M{"_id": reasonID}).Decode(&reason)
  return reason, err
}

func (r *videoReportRepository) FindReportReasons(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.ReportReason, error) {
  cursor, err := r.db.Collection(reportReasonCollection).Find(ctx, filter, opts)
  if err != nil {
    return nil, err
  }
  defer cursor.Close(ctx)

  var reasons []model.ReportReason
  if err := cursor.All(ctx, &reasons); err != nil {
    return nil, err
  }
  return reasons, nil
}

func (r *videoReportRepository) CountReportReasons(ctx context.Context, filter bson.M) (int64, error) {
  return r.db.Collection(reportReasonCollection).CountDocuments(ctx, filter)
}

// ReportReasonCursorInfo represents cursor information for report reasons pagination
type ReportReasonCursorInfo struct {
  ID        string    `json:"id"`
  CreatedAt time.Time `json:"created_at"`
}

// GetReportReasonsWithCursor returns report reasons with cursor-based pagination
func (r *videoReportRepository) GetReportReasonsWithCursor(ctx context.Context, params model.ReportReasonCursorParams) (*model.ReportReasonCursorResponse, error) {
  limit := 10
  if params.Limit != nil && *params.Limit > 0 {
    limit = *params.Limit
  }

  // Build filter
  filter := bson.M{}
  if params.IsActive != nil {
    filter["is_active"] = *params.IsActive
  }

  // Decode cursor if provided
  var cursorInfo *ReportReasonCursorInfo
  if params.Cursor != nil && *params.Cursor != "" {
    data, err := base64.URLEncoding.DecodeString(*params.Cursor)
    if err != nil {
      return nil, fmt.Errorf("failed to decode cursor: %w", err)
    }
    cursorInfo = &ReportReasonCursorInfo{}
    if err := json.Unmarshal(data, cursorInfo); err != nil {
      return nil, fmt.Errorf("failed to unmarshal cursor info: %w", err)
    }
  }

  // Add cursor condition if cursor is provided
  if cursorInfo != nil {
    filter["$or"] = []bson.M{
      {"created_at": bson.M{"$lt": cursorInfo.CreatedAt}},
      {
        "created_at": cursorInfo.CreatedAt,
        "_id":        bson.M{"$gt": cursorInfo.ID},
      },
    }
  }

  // Build find options
  opts := options.Find().
    SetSort(bson.M{"created_at": -1}).
    SetLimit(int64(limit + 1))

  cursor, err := r.db.Collection(reportReasonCollection).Find(ctx, filter, opts)
  if err != nil {
    return nil, err
  }
  defer cursor.Close(ctx)

  var reasons []model.ReportReason
  if err := cursor.All(ctx, &reasons); err != nil {
    return nil, err
  }

  // Check if there are more results
  hasNext := len(reasons) > limit
  if hasNext {
    reasons = reasons[:limit]
  }

  // Generate next cursor
  var nextCursor string
  if hasNext && len(reasons) > 0 {
    lastReason := reasons[len(reasons)-1]
    cursorData := ReportReasonCursorInfo{
      ID:        lastReason.ID.Hex(),
      CreatedAt: lastReason.CreatedAt,
    }
    data, err := json.Marshal(cursorData)
    if err != nil {
      return nil, fmt.Errorf("failed to marshal next cursor: %w", err)
    }
    nextCursor = base64.URLEncoding.EncodeToString(data)
  }

  // Count total (without cursor filter)
  countFilter := bson.M{}
  if params.IsActive != nil {
    countFilter["is_active"] = *params.IsActive
  }
  total, err := r.db.Collection(reportReasonCollection).CountDocuments(ctx, countFilter)
  if err != nil {
    total = 0
  }

  return &model.ReportReasonCursorResponse{
    Reasons:       reasons,
    Total:         total,
    NumberOfItems: len(reasons),
    HasNext:       hasNext,
    NextCursor:    nextCursor,
  }, nil
}

// Video Reports Implementation

func (r *videoReportRepository) CreateVideoReport(ctx context.Context, report model.VideoReport) (model.VideoReport, error) {
  report.ID = bson.NewObjectID()
  report.CreatedAt = time.Now()
  report.UpdatedAt = time.Now()
  report.Status = model.ReportStatusPending

  _, err := r.db.Collection(videoReportCollection).InsertOne(ctx, report)
  if err != nil {
    return model.VideoReport{}, err
  }
  return report, nil
}

func (r *videoReportRepository) UpdateVideoReport(ctx context.Context, reportID bson.ObjectID, update bson.M) error {
  update["updated_at"] = time.Now()
  result, err := r.db.Collection(videoReportCollection).UpdateOne(
    ctx,
    bson.M{"_id": reportID},
    bson.M{"$set": update},
  )
  if err != nil {
    return err
  }
  if result.MatchedCount == 0 {
    return mongo.ErrNoDocuments
  }
  return nil
}

func (r *videoReportRepository) DeleteVideoReport(ctx context.Context, reportID bson.ObjectID) error {
  result, err := r.db.Collection(videoReportCollection).DeleteOne(ctx, bson.M{"_id": reportID})
  if err != nil {
    return err
  }
  if result.DeletedCount == 0 {
    return mongo.ErrNoDocuments
  }
  return nil
}

func (r *videoReportRepository) FindVideoReportByID(ctx context.Context, reportID bson.ObjectID) (model.VideoReport, error) {
  var report model.VideoReport
  err := r.db.Collection(videoReportCollection).FindOne(ctx, bson.M{"_id": reportID}).Decode(&report)
  return report, err
}

func (r *videoReportRepository) FindVideoReports(ctx context.Context, filter bson.M, opts *options.FindOptionsBuilder) ([]model.VideoReport, error) {
  cursor, err := r.db.Collection(videoReportCollection).Find(ctx, filter, opts)
  if err != nil {
    return nil, err
  }
  defer cursor.Close(ctx)

  var reports []model.VideoReport
  if err := cursor.All(ctx, &reports); err != nil {
    return nil, err
  }
  return reports, nil
}

func (r *videoReportRepository) CountVideoReports(ctx context.Context, filter bson.M) (int64, error) {
  return r.db.Collection(videoReportCollection).CountDocuments(ctx, filter)
}

func (r *videoReportRepository) FindVideoReportsByVideoID(ctx context.Context, videoID string) ([]model.VideoReport, error) {
  return r.FindVideoReports(ctx, bson.M{"video_id": videoID}, nil)
}

// ReportedVideoCursorInfo represents cursor information for reported videos pagination
type ReportedVideoCursorInfo struct {
  VideoID      string    `json:"video_id"`
  LatestReport time.Time `json:"latest_report"`
}

// GetReportedVideosGroupedWithCursor aggregates video reports grouped by video_id with cursor pagination
func (r *videoReportRepository) GetReportedVideosGroupedWithCursor(ctx context.Context, params model.ReportedVideosGroupPaginationParams) (*model.ReportedVideosGroupCursorResponse, error) {
  limit := 10
  if params.Limit != nil && *params.Limit > 0 {
    limit = *params.Limit
  }

  matchStage := bson.M{}
  if params.Status != nil {
    matchStage["status"] = *params.Status
  }

  // Decode cursor if provided
  var cursorInfo *ReportedVideoCursorInfo
  if params.Cursor != nil && *params.Cursor != "" {
    data, err := base64.URLEncoding.DecodeString(*params.Cursor)
    if err != nil {
      return nil, fmt.Errorf("failed to decode cursor: %w", err)
    }
    cursorInfo = &ReportedVideoCursorInfo{}
    if err := json.Unmarshal(data, cursorInfo); err != nil {
      return nil, fmt.Errorf("failed to unmarshal cursor info: %w", err)
    }
  }

  // Build aggregation pipeline
  pipeline := mongo.Pipeline{
    {{Key: "$match", Value: matchStage}},
    {{Key: "$group", Value: bson.M{
      "_id":           "$video_id",
      "report_count":  bson.M{"$sum": 1},
      "reports":       bson.M{"$push": "$$ROOT"},
      "latest_report": bson.M{"$max": "$created_at"},
    }}},
    {{Key: "$sort", Value: bson.M{"latest_report": -1}}},
  }

  // Add cursor condition if cursor is provided
  if cursorInfo != nil {
    pipeline = append(pipeline, bson.D{{Key: "$match", Value: bson.M{
      "$or": []bson.M{
        {"latest_report": bson.M{"$lt": cursorInfo.LatestReport}},
        {
          "latest_report": cursorInfo.LatestReport,
          "_id":           bson.M{"$gt": cursorInfo.VideoID},
        },
      },
    }}})
  }

  // Add limit + 1 to check if there are more results
  pipeline = append(pipeline, bson.D{{Key: "$limit", Value: limit + 1}})

  cursor, err := r.db.Collection(videoReportCollection).Aggregate(ctx, pipeline)
  if err != nil {
    return nil, err
  }
  defer cursor.Close(ctx)

  var videos []model.ReportedVideoGroupResponse
  if err := cursor.All(ctx, &videos); err != nil {
    return nil, err
  }

  // Check if there are more results
  hasNext := len(videos) > limit
  if hasNext {
    videos = videos[:limit]
  }

  // Generate next cursor
  var nextCursor string
  if hasNext && len(videos) > 0 {
    lastVideo := videos[len(videos)-1]
    cursorData := ReportedVideoCursorInfo{
      VideoID:      lastVideo.VideoID,
      LatestReport: lastVideo.LatestReport,
    }
    data, err := json.Marshal(cursorData)
    if err != nil {
      return nil, fmt.Errorf("failed to marshal next cursor: %w", err)
    }
    nextCursor = base64.URLEncoding.EncodeToString(data)
  }

  // Count total grouped videos
  countPipeline := mongo.Pipeline{
    {{Key: "$match", Value: matchStage}},
    {{Key: "$group", Value: bson.M{
      "_id": "$video_id",
    }}},
    {{Key: "$count", Value: "total"}},
  }

  countCursor, err := r.db.Collection(videoReportCollection).Aggregate(ctx, countPipeline)
  if err != nil {
    return nil, err
  }
  defer countCursor.Close(ctx)

  var countResult []struct {
    Total int64 `bson:"total"`
  }
  if err := countCursor.All(ctx, &countResult); err != nil {
    return nil, err
  }

  total := int64(0)
  if len(countResult) > 0 {
    total = countResult[0].Total
  }

  // Fetch video info for each reported video
  for i := range videos {
    videoInfo, err := r.reelRepo.FindOneByID(ctx, videos[i].VideoID, &bson.M{})
    if err == nil {
      videos[i].VideoInfo = &videoInfo
    }
  }

  return &model.ReportedVideosGroupCursorResponse{
    Videos:        videos,
    Total:         total,
    NumberOfItems: len(videos),
    HasNext:       hasNext,
    NextCursor:    nextCursor,
  }, nil
}

// UpdateVideoHiddenStatus updates the hidden status of a single video
func (r *videoReportRepository) UpdateVideoHiddenStatus(ctx context.Context, videoID string, isHidden bool) error {
  result, err := r.db.Collection(reelCollection).UpdateOne(
    ctx,
    bson.M{"_id": videoID},
    bson.M{
      "$set": bson.M{
        "is_hidden":  isHidden,
        "updated_at": time.Now(),
      },
    },
  )
  if err != nil {
    return err
  }
  if result.MatchedCount == 0 {
    return mongo.ErrNoDocuments
  }
  return nil
}

// UpdateMultipleVideosHiddenStatus updates the hidden status of multiple videos
func (r *videoReportRepository) UpdateMultipleVideosHiddenStatus(ctx context.Context, videoIDs []string, isHidden bool) ([]model.UpdateVideoHiddenStatusResponse, error) {
  var responses []model.UpdateVideoHiddenStatusResponse

  for _, videoID := range videoIDs {
    response := model.UpdateVideoHiddenStatusResponse{
      VideoID:  videoID,
      IsHidden: isHidden,
    }

    err := r.UpdateVideoHiddenStatus(ctx, videoID, isHidden)
    if err != nil {
      response.Success = false
      response.Error = err.Error()
    } else {
      response.Success = true
    }

    responses = append(responses, response)
  }

  return responses, nil
}

// UpdateVideoReportStatus updates the status of a single video report
func (r *videoReportRepository) UpdateVideoReportStatus(ctx context.Context, reportID bson.ObjectID, status model.ReportStatus) error {
  result, err := r.db.Collection(videoReportCollection).UpdateOne(
    ctx,
    bson.M{"_id": reportID},
    bson.M{
      "$set": bson.M{
        "status":     status,
        "updated_at": time.Now(),
      },
    },
  )
  if err != nil {
    return err
  }
  if result.MatchedCount == 0 {
    return mongo.ErrNoDocuments
  }
  return nil
}

// UpdateMultipleReportsStatus updates the status of multiple video reports
func (r *videoReportRepository) UpdateMultipleReportsStatus(ctx context.Context, reportIDs []string, status model.ReportStatus) (*model.MarkReportsReviewedResponse, error) {
  response := &model.MarkReportsReviewedResponse{
    Results: make([]model.MarkReportsStatusResponse, 0, len(reportIDs)),
    Success: 0,
    Failed:  0,
  }

  for _, reportID := range reportIDs {
    result := model.MarkReportsStatusResponse{
      ReportID: reportID,
      Status:   string(status),
    }

    objectID, err := bson.ObjectIDFromHex(reportID)
    if err != nil {
      result.Success = false
      result.Error = "invalid report ID format"
      response.Results = append(response.Results, result)
      response.Failed++
      continue
    }

    err = r.UpdateVideoReportStatus(ctx, objectID, status)
    if err != nil {
      result.Success = false
      result.Error = err.Error()
      response.Results = append(response.Results, result)
      response.Failed++
      continue
    }

    result.Success = true
    response.Results = append(response.Results, result)
    response.Success++
  }

  return response, nil
}

// UpdateReportStatusByVideoIDs updates the status of all reports for given video IDs
func (r *videoReportRepository) UpdateReportStatusByVideoIDs(ctx context.Context, videoIDs []string, status model.ReportStatus) error {
  _, err := r.db.Collection(videoReportCollection).UpdateMany(
    ctx,
    bson.M{"video_id": bson.M{"$in": videoIDs}, "status": model.ReportStatusReviewed}, // with status = reviewed
    bson.M{
      "$set": bson.M{
        "status":     status,
        "updated_at": time.Now(),
      },
    },
  )
  return err
}

// CountVideoReportsByStatus counts video reports by status within a date range
func (r *videoReportRepository) CountVideoReportsByStatus(ctx context.Context, status model.ReportStatus, startDate, endDate *time.Time) (int64, error) {
  filter := bson.M{"status": status}

  return r.db.Collection(videoReportCollection).CountDocuments(ctx, filter)
}
