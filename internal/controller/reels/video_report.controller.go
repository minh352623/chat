package reels

import (
	"ecom/internal/model"
	"ecom/internal/service/reels"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

var VideoReports = new(VideoReportController)

type VideoReportController struct{}

func NewVideoReportController() *VideoReportController {
	return &VideoReportController{}
}

// CreateReportReason godoc
// @Summary Create a new report reason
// @Description Create a new predefined reason for reporting videos
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param body body model.CreateReportReasonArgs true "Create Report Reason"
// @Success 201 {object} response.ResponseData{data=model.ReportReason}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/report-reasons [post]
func (c *VideoReportController) CreateReportReason(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var args model.CreateReportReasonArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	reason, err := reels.VideoReportService().CreateReportReason(ctx, args)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, reason)
}

// UpdateReportReason godoc
// @Summary Update a report reason
// @Description Update an existing report reason
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Report Reason ID"
// @Param body body model.UpdateReportReasonArgs true "Update Report Reason"
// @Success 200 {object} response.ResponseData{data=model.ReportReason}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/report-reasons/{id} [put]
func (c *VideoReportController) UpdateReportReason(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reasonID := ctx.Param("id")
	if reasonID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Report reason ID is required")
		return
	}

	var args model.UpdateReportReasonArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	reason, err := reels.VideoReportService().UpdateReportReason(ctx, reasonID, args)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reason)
}

// DeleteReportReason godoc
// @Summary Delete a report reason
// @Description Delete an existing report reason
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Report Reason ID"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/report-reasons/{id} [delete]
func (c *VideoReportController) DeleteReportReason(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reasonID := ctx.Param("id")
	if reasonID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Report reason ID is required")
		return
	}

	err = reels.VideoReportService().DeleteReportReason(ctx, reasonID)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"message": "Report reason deleted successfully",
		"id":      reasonID,
	})
}

// GetReportReasonByID godoc
// @Summary Get a report reason by ID
// @Description Get details of a specific report reason
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Report Reason ID"
// @Success 200 {object} response.ResponseData{data=model.ReportReason}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/report-reasons/{id} [get]
func (c *VideoReportController) GetReportReasonByID(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reasonID := ctx.Param("id")
	if reasonID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Report reason ID is required")
		return
	}

	reason, err := reels.VideoReportService().GetReportReasonByID(ctx, reasonID)
	if err != nil {
		response.ErrorResponse(ctx, response.NotFound, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reason)
}

// ListReportReasons godoc
// @Summary List all report reasons with cursor pagination
// @Description Get a cursor-paginated list of report reasons
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Number of items to fetch (default: 10)"
// @Param is_active query bool false "Filter by active status"
// @Success 200 {object} response.ResponseData{data=model.ReportReasonCursorResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/report-reasons [get]
func (c *VideoReportController) ListReportReasons(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var params model.ReportReasonCursorParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	reasons, err := reels.VideoReportService().ListReportReasons(ctx, params)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reasons)
}

// ListReportReasonsForUser godoc
// @Summary List active report reasons for users with cursor pagination
// @Description Get a cursor-paginated list of active report reasons that users can use to report videos
// @Tags User - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Number of items to fetch (default: 10)"
// @Success 200 {object} response.ResponseData{data=model.ReportReasonCursorResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/report-reasons [get]
func (c *VideoReportController) ListReportReasonsForUser(ctx *gin.Context) {
	_, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var params model.ReportReasonCursorParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	isActive := true
	params.IsActive = &isActive

	reasons, err := reels.VideoReportService().ListReportReasons(ctx, params)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reasons)
}

// CreateVideoReport godoc
// @Summary Report a video
// @Description Submit a report for a specific video
// @Tags User - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param body body model.CreateVideoReportArgs true "Create Video Report"
// @Success 201 {object} response.ResponseData{data=model.VideoReport}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/reports [post]
func (c *VideoReportController) CreateVideoReport(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var args model.CreateVideoReportArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	report, err := reels.VideoReportService().CreateVideoReport(ctx, userInfo, args)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, report)
}

// CreateVideoReportWithReasons godoc
// @Summary Report a video with multiple reasons
// @Description Submit multiple reports for a specific video with different reasons
// @Tags User - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param body body model.CreateVideoReportWithReasonsArgs true "Create Video Report with Multiple Reasons"
// @Success 201 {object} response.ResponseData{data=model.CreateVideoReportWithReasonsResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/reports/batch [post]
func (c *VideoReportController) CreateVideoReportWithReasons(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var args model.CreateVideoReportWithReasonsArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	result, err := reels.VideoReportService().CreateVideoReportWithReasons(ctx, userInfo.Sub.String(), args)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, result)
}

// GetReportedVideosGrouped godoc
// @Summary Get reported videos grouped by video ID with cursor pagination
// @Description Get a cursor-paginated list of reported videos grouped by video ID with report counts
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param cursor query string false "Cursor for pagination"
// @Param limit query int false "Number of items to fetch (default: 10)"
// @Param status query string false "Filter by report status (pending, reviewed, resolved, rejected)"
// @Success 200 {object} response.ResponseData{data=model.ReportedVideosGroupCursorResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/reported-videos [get]
func (c *VideoReportController) GetReportedVideosGrouped(ctx *gin.Context) {
	_, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var params model.ReportedVideosGroupPaginationParams
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	videos, err := reels.VideoReportService().GetReportedVideosGrouped(ctx, params)
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, videos)
}

// MarkReportsAsReviewed godoc
// @Summary Mark video reports as reviewed
// @Description Mark multiple video reports as reviewed by report IDs
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param body body model.MarkReportsReviewedArgs true "Mark Reports as Reviewed"
// @Success 200 {object} response.ResponseData{data=model.MarkReportsReviewedResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/reports/reviewed [put]
func (c *VideoReportController) MarkReportsAsReviewed(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var args model.MarkReportsReviewedArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	result, err := reels.VideoReportService().MarkReportsAsReviewed(ctx, args, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, result)
}

// GetReportsByVideoID godoc
// @Summary Get reports for a specific video
// @Description Get all reports for a specific video by video ID with video info
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Video ID"
// @Success 200 {object} response.ResponseData{data=model.VideoReportDetailWithVideoInfo}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/reported-videos/{id}/reports [get]
func (c *VideoReportController) GetReportsByVideoID(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	videoID := ctx.Param("id")
	if videoID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Video ID is required")
		return
	}

	reports, err := reels.VideoReportService().GetReportsByVideoID(ctx, videoID, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reports)
}

// UpdateVideoHiddenStatus godoc
// @Summary Update video hidden status
// @Description Update the hidden status of a single video
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Video ID"
// @Param body body map[string]bool true "Hidden status (is_hidden: true/false)"
// @Success 200 {object} response.ResponseData
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/videos/{id}/hidden [put]
func (c *VideoReportController) UpdateVideoHiddenStatus(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	videoID := ctx.Param("id")
	if videoID == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Video ID is required")
		return
	}

	var body struct {
		IsHidden bool `json:"is_hidden"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	err = reels.VideoReportService().UpdateVideoHiddenStatus(ctx, videoID, body.IsHidden, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"message":   "Video hidden status updated successfully",
		"video_id":  videoID,
		"is_hidden": body.IsHidden,
	})
}

// UpdateMultipleVideosHiddenStatus godoc
// @Summary Update hidden status for multiple videos
// @Description Update the hidden status of multiple videos at once
// @Tags Dashboard - Video Reports
// @Accept json
// @Produce json
// @Security bearerToken
// @Param body body model.UpdateVideoHiddenStatusArgs true "Update Multiple Videos Hidden Status"
// @Success 200 {object} response.ResponseData{data=[]model.UpdateVideoHiddenStatusResponse}
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/dashboard/videos/hidden-batch [put]
func (c *VideoReportController) UpdateMultipleVideosHiddenStatus(ctx *gin.Context) {
	userInfo, err := auth.BindInternalUser(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	var args model.UpdateVideoHiddenStatusArgs
	if err := ctx.ShouldBindJSON(&args); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	responses, err := reels.VideoReportService().UpdateMultipleVideosHiddenStatus(ctx, args, userInfo.Sub.String())
	if err != nil {
		response.ErrorResponse(ctx, response.InternalServerError, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, responses)
}
