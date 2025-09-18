package model

import consts "ecom/pkg/const"

type GetAllItemsParams struct {
	Collection consts.DashboardCollection
	Filter     map[string]interface{}
	Search     map[string]interface{}
	Params     map[string][]string
}
