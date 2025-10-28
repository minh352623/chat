package httpclient

import (
	"context"
	"ecom/global"
	"ecom/internal/model"
	"ecom/internal/service/redis"
	"ecom/internal/utils"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"net/http"
	"time"

	"go.uber.org/zap"
)

type ICmsClient interface {
	GetAllItems(ctx context.Context, params *model.GetAllItemsParams, isCaches ...bool) (int, []map[string]interface{}, error)
	GetSingleItem(ctx context.Context, params *model.GetAllItemsParams, isCaches ...bool) (int, map[string]interface{}, error)
}

type cmsClient struct{}

func NewCmsClient() ICmsClient {
	return &cmsClient{}
}

// GetAllItems implements ICmsClient.
func (c *cmsClient) GetAllItems(ctx context.Context, params *model.GetAllItemsParams, isCaches ...bool) (int, []map[string]interface{}, error) {
	isCache := true
	if len(isCaches) > 0 {
		isCache = isCaches[0]
	}
	codeResult, res, err := getAllItemsFromLockDb(ctx, params, "cms_get_all_items", isCache)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, res, nil
}

// GetSingleItem implements ICmsClient.
func (c *cmsClient) GetSingleItem(ctx context.Context, params *model.GetAllItemsParams, isCaches ...bool) (int, map[string]interface{}, error) {
	isCache := true
	if len(isCaches) > 0 {
		isCache = isCaches[0]
	}
	codeResult, data, err := getAllItemsFromLockDb(ctx, params, "cms_get_single_item", isCache)
	if err != nil {
		return codeResult, nil, err
	}

	return codeResult, data[0], nil
}

func getAllItemsFromLockDb(ctx context.Context, params *model.GetAllItemsParams, key string, isCache bool) (code int, res []map[string]interface{}, err error) {
	second := 60 * 60 * 24 * 150
	var resultCode int
	var resultData []map[string]interface{}

	if params.Params == nil {
		params.Params = make(map[string][]string)
	}

	if len(params.Filter) > 0 {
		paramsFilter := make(map[string][]string)
		utils.BuildNestedParams(paramsFilter, "", "filter", params.Filter)

		maps.Copy(params.Params, paramsFilter)
	}

	if len(params.Search) > 0 {
		paramsSearch := make(map[string][]string)
		utils.BuildNestedParams(paramsSearch, "", "search", params.Search)

		maps.Copy(params.Params, paramsSearch)
	}

	cacheKey := fmt.Sprintf("%s_%s_%s", key, params.Collection, utils.BuildQueryParams(params.Params))

	cacheValue, err := redis.RedisService().Get(ctx, cacheKey)
	if err == nil && cacheValue != "" && isCache {
		var data []map[string]interface{}
		if err := json.Unmarshal([]byte(cacheValue), &data); err == nil {
			return http.StatusOK, data, nil
		}
	}

	err = redis.RedisService().WithDistributedLock(ctx, cacheKey, int64(second), func(ctx context.Context) error {
		url := fmt.Sprintf("%s/items/%s", global.Config.Directus.Url, params.Collection)

		if len(params.Params) > 0 {
			url += fmt.Sprintf("?%s", utils.BuildQueryParams(params.Params))
		}

		headers := map[string]string{
			"Authorization": "Bearer " + global.Config.Directus.AccessToken,
		}

		codeResult, body, requestErr := utils.Request("GET", url, nil, headers)
		resultCode = codeResult
		var respMap map[string]interface{}
		err := json.Unmarshal(body, &respMap)
		if err != nil {
			return err
		}

		if requestErr != nil {
			firstErr := respMap["errors"].([]interface{})[0].(map[string]interface{})
			message := firstErr["message"]
			return errors.New(utils.InterfaceToString(message))
		}

		dataList, ok := respMap["data"].([]interface{})
		if !ok {
			// return fmt.Errorf("unexpected response format")
			dataSingle, ok := respMap["data"].(map[string]interface{})
			if !ok {
				return fmt.Errorf("unexpected response format")
			}
			dataList = []interface{}{dataSingle}
		}
		global.Logger.Info("dataList", zap.Any("dataList", dataList))

		// Convert each item to map[string]interface{}
		var result []map[string]interface{}
		for _, item := range dataList {
			if m, ok := item.(map[string]interface{}); ok {
				result = append(result, m)
			}
		}
		resultData = result
		jsonRes, err := json.Marshal(resultData)
		if err != nil {
			return err
		}
		err = redis.RedisService().Set(ctx, cacheKey, string(jsonRes), time.Second*time.Duration(second))
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	return resultCode, resultData, nil

}
