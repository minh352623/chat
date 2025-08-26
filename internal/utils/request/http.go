package request

import (
	"fmt"
	"net/url"
)

type Request struct {
	Url         string
	Data        interface{}
	PrivateKey  string
	DataEncrypt string
	Method      string
}
type RequestInternal struct {
	Url    string
	Data   interface{}
	Method string
}

func FormatResponse(result interface{}, field string) (interface{}, error) {
	if data, ok := result.(map[string]interface{}); ok {
		// First check if there's an error response
		if done, hasDone := data["success"].(bool); hasDone && done == false {
			// This is an error case
			msg := "Unknown error"
			status := 500
			if msgStr, hasMsg := data["message"].(string); hasMsg {
				msg = msgStr
			}
			if statusFloat, hasStatus := data["status"].(float64); hasStatus {
				status = int(statusFloat)
			}
			return nil, fmt.Errorf("API error (status %d): %s", status, msg)
		}

		// If no error, try to get the data
		if field == "" {
			return data, nil
		}
		if dataConvert, exists := data[field]; exists {
			return dataConvert, nil
		}
	}
	return nil, fmt.Errorf("invalid response structure from API")
}

func BuildQueryParams(data map[string]string) string {
	query := url.Values{}
	for key, value := range data {
		query.Add(key, value)
	}
	return query.Encode()
}

// func CallHttpWithInternal(requestData RequestInternal) (interface{}, error) {
// 	global.Logger.Info("CallHttpWithInternal", zap.Any("requestData", requestData.Data))
// 	var request *http.Request
// 	var err error
// 	switch requestData.Method {
// 	case "POST":
// 		finalJson, err := json.Marshal(requestData.Data)
// 		if err != nil {
// 			return nil, err
// 		}
// 		request, err = http.NewRequest("POST", requestData.Url, bytes.NewBuffer(finalJson))
// 		if err != nil {
// 			return nil, err
// 		}
// 	case "GET":
// 		request, err = http.NewRequest("GET", requestData.Url, nil)
// 		if err != nil {
// 			return nil, err
// 		}
// 	default:
// 		return nil, errors.New("method not supported")
// 	}

// 	request.Header.Set("Content-Type", "application/json")
// 	request.Header.Set("Authorization", "Basic "+global.Config.Service.BasicAuthNotification)
// 	// Gửi request
// 	client := &http.Client{}
// 	resp, err := client.Do(request)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer resp.Body.Close()
// 	var result interface{}
// 	decoder := json.NewDecoder(resp.Body)
// 	if err := decoder.Decode(&result); err != nil {
// 		return nil, fmt.Errorf("error decoding response: %v", err)
// 	}

// 	if resp.StatusCode >= 400 {
// 		return nil, fmt.Errorf("call to %s failed with status %d: %v", requestData.Url, resp.StatusCode, result)
// 	}

// 	return result, nil
// }
