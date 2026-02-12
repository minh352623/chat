package dtos

type AverageWatchTimeResponse struct {
	Status     string `json:"status"`
	Data       Data   `json:"data"`
	Message    string `json:"message"`
	Success    bool   `json:"success"`
	StatusCode int    `json:"statusCode"`
}

type Data struct {
	UserID             string `json:"userId"`
	AverageWatchTimeMs int64  `json:"averageWatchTimeMs"`
	TotalDays          int    `json:"totalDays"`
	TotalAnalysisDays  int    `json:"totalAnalysisDays"`
}

type AverageWatchTimeUsersResponse struct {
	Status     string `json:"status"`
	Data       []Data `json:"data"`
	Message    string `json:"message"`
	Success    bool   `json:"success"`
	StatusCode int    `json:"statusCode"`
}
