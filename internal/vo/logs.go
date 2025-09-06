package vo

import "time"

type GetLogsByActionReq struct {
	Action   string    `form:"action" binding:"required"`
	FromDate time.Time `form:"from_date" binding:"required"`
	ToDate   time.Time `form:"to_date" binding:"required"`
}
