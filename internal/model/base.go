package model

type PaginationRequest struct {
	Page  *int64 `form:"page" json:"page"`
	Limit *int64 `form:"limit" json:"limit"`
}

type PaginationResponse struct {
	PaginationRequest
	TotalPages   int64 `json:"totalPages"`
	TotalRecords int64 `json:"totalRecords"`
}
