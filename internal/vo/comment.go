package vo

type CreateCommentTreeRequest struct {
	PostID          string `json:"post_id" binding:"required"`
	CommenterID     string `json:"commenter_id" binding:"required"`
	Content         string `json:"content" binding:"required"`
	ParentCommentID string `json:"parent_comment_id" binding:"omitempty"`
}
