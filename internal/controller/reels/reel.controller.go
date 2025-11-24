package reels

import (
	"bytes"
	"ecom/internal/model"
	"ecom/internal/service/reels"
	"ecom/internal/utils/auth"
	"ecom/pkg/response"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

var Reels = new(ReelController)

type ReelController struct{}

func NewReelController() *ReelController {
	return &ReelController{}
}

// UpdateReelForAdmin godoc
// @Summary Update a reel
// @Description Update a post with the provided content
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Param request body model.UpdateReelArgs true "Reel update request"
// @Success 200 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin/{id} [put]
// @Param api_key query string true "Api key"
func (c *ReelController) UpdateReelForAdmin(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelId := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	var req model.UpdateReelArgs
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request body")
		return
	}

	reelResponse, err := reels.ReelHandlerService().UpdateReelForAdmin(ctx, userInfo.Sub.String(), req, apiKey, reelId)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reelResponse)
}

// GetReelByIDForAdmin Detail godoc
// @Summary Detail reels
// @Description Cursor-based reels
// @Tags reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel id"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin/{id} [get]
func (c *ReelController) GetReelByIDForAdmin(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	reelID := ctx.Param("id")

	var cursorParams model.ReelCursorParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	res, err := reels.ReelInfoService().GetReelByIDForAdmin(ctx, reelID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// DeleteReelForAdmin godoc
// @Summary Delete a reel
// @Description Delete a reel by its ID
// @Tags reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin/{id} [delete]
// @Param api_key query string true "Api key"
func (c *ReelController) DeleteReelForAdmin(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	err = reels.ReelHandlerService().DeleteReelForAdmin(ctx, reelID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"message": "Reel was deleted successful",
		"id":      reelID,
		"status":  model.ReelStatusDeleted,
	})
}

// AdminLists ListReelsByAdmin godoc
// @Summary List reels
// @Description Cursor-based reels
// @Tags reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.ReelCursorParams false "Cursor for pagination"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin [get]
func (c *ReelController) AdminLists(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	var cursorParams model.ReelCursorParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	res, err := reels.ReelInfoService().GetReelsWithCursorForAdmin(ctx, userInfo.Sub.String(), apiKey, cursorParams)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// ApprovedReelStatus Approved the status of a reel ApprovedReelStatus godoc
// @Summary Approved reels status
// @Description Approved reel status
// @Tags reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param args body model.ApprovedReelStatusArgs tru "Approved reels status"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/admin/approved-status [post]
func (c *ReelController) ApprovedReelStatus(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	var approvedArgs model.ApprovedReelStatusArgs

	if err := ctx.ShouldBindJSON(&approvedArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	res, err := reels.ReelHandlerService().ApprovingReelStatus(ctx, userInfo.Sub.String(), approvedArgs, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// GetReelByID Detail godoc
// @Summary Detail reels
// @Description Cursor-based reels
// @Tags reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel id"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id} [get]
func (c *ReelController) GetReelByID(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	reelID := ctx.Param("id")

	var cursorParams model.ReelCursorParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	res, err := reels.ReelInfoService().GetReelByIDForUser(ctx, reelID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// Lists ListActivities godoc
// @Summary List reels
// @Description Cursor-based reels
// @Tags reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param query query model.ReelCursorParams false "Cursor for pagination"
// @Param api_key query string true "Api key"
// @Failure 400 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels [get]
func (c *ReelController) Lists(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	var cursorParams model.ReelCursorParams

	if err := ctx.ShouldBindQuery(&cursorParams); err != nil {
		fmt.Println(err)
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	res, err := reels.ReelInfoService().GetReelsWithCursorForUser(ctx, userInfo.Sub.String(), apiKey, cursorParams)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, res)
}

// CreateReel CreatePost godoc
// @Summary Create a new reel
// @Description Create a new reel with the provided content
// @Tags reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param request body model.CreateReelArgs true "Reel creation request"
// @Param api_key query string true "Api key"
// @Success 201 {object} model.ReelResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels [post]
func (c *ReelController) CreateReel(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}

	var rawRequest map[string]interface{}
	if err := ctx.ShouldBindJSON(&rawRequest); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request body")
		return
	}
	if scheduledAt, exists := rawRequest["scheduled_at"]; exists && scheduledAt == "" {
		delete(rawRequest, "scheduled_at")
	}
	jsonRawData, err := json.Marshal(rawRequest)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request data")
		return
	}
	reader := bytes.NewReader(jsonRawData) // Handle the case use empty string for scheduled_at
	ctx.Request.Body = io.NopCloser(reader)

	var reelArgs model.CreateReelArgs

	if err := ctx.ShouldBindJSON(&reelArgs); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	if reelArgs.ScheduledAt != nil {
		parsedTime := *reelArgs.ScheduledAt
		t, err := time.Parse(time.RFC3339, parsedTime.String())
		if err != nil {
			fmt.Println("Error parsing time:", err)
			return
		}
		reelArgs.ScheduledAt = &t
	}

	jsonData, err := json.Marshal(reelArgs)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Error processing request")
		return
	}

	var req model.CreateReelArgs
	if err := json.Unmarshal(jsonData, &req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request format")
		return
	}

	newReal, err := reels.ReelHandlerService().CreateReel(ctx, userInfo.Sub.String(), req, apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusCreated, newReal)
}

// UpdateReel godoc
// @Summary Update a reel
// @Description Update a post with the provided content
// @Tags posts
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Param request body model.UpdateReelArgs true "Reel update request"
// @Success 200 {object} model.PostResponse
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id} [put]
// @Param api_key query string true "Api key"
func (c *ReelController) UpdateReel(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelId := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	var req model.UpdateReelArgs
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, "Invalid request body")
		return
	}

	reelResponse, err := reels.ReelHandlerService().UpdateReelForUser(ctx, userInfo.Sub.String(), req, apiKey, reelId)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, reelResponse)
}

// DeleteReel godoc
// @Summary Delete a reel
// @Description Delete a reel by its ID
// @Tags reels
// @Accept json
// @Produce json
// @Security bearerToken
// @Param id path string true "Reel ID"
// @Success 204 "No Content"
// @Failure 400 {object} response.ResponseData
// @Failure 401 {object} response.ResponseData
// @Failure 404 {object} response.ResponseData
// @Failure 500 {object} response.ResponseData
// @Router /reels/{id} [delete]
// @Param api_key query string true "Api key"
func (c *ReelController) DeleteReel(ctx *gin.Context) {
	userInfo, err := auth.BindUserInfo(ctx)
	if err != nil {
		response.ErrorResponse(ctx, response.BadRequest, err.Error())
		return
	}

	reelID := ctx.Param("id")
	apiKey := ctx.Query("api_key")
	if apiKey == "" {
		response.ErrorResponse(ctx, response.BadRequest, "Api key is required")
		return
	}
	err = reels.ReelHandlerService().DeleteReel(ctx, reelID, userInfo.Sub.String(), apiKey)
	if err != nil {
		response.ErrorResponse(ctx, response.InvalidRequest, err.Error())
		return
	}

	response.SuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"message": "Reel was deleted successful",
		"id":      reelID,
		"status":  model.ReelStatusDeleted,
	})
}
