package utils

import (
	"time"
)

// Stats calculation utilities
func CalculateAverage(value, count int64) float64 {
	if count == 0 {
		return 0
	}
	return float64(value) / float64(count)
}

func CalculateRatio(numerator, denominator int64) float64 {
	if denominator == 0 {
		return 0
	}
	return float64(numerator) / float64(denominator)
}

func CalculateEngagementRate(likes, views, comments int64) float64 {
	if views == 0 {
		return 0
	}
	totalEngagement := likes + comments
	return (float64(totalEngagement) / float64(views)) * 100
}

func GetDateRangeForPeriod(period string) (time.Time, time.Time) {
	now := time.Now()

	switch period {
	case "day":
		start := now.Truncate(24 * time.Hour)
		return start, now
	case "week":
		start := now.AddDate(0, 0, -7)
		return start, now
	case "month":
		start := now.AddDate(0, -1, 0)
		return start, now
	case "quarter":
		start := now.AddDate(0, -3, 0)
		return start, now
	case "year":
		start := now.AddDate(-1, 0, 0)
		return start, now
	default:
		start := now.AddDate(0, 0, -7)
		return start, now
	}
}

func CalculateGrowthRate(current, previous int64) float64 {
	if previous == 0 {
		if current > 0 {
			return 100.0 // 100% growth from zero
		}
		return 0
	}
	return ((float64(current) - float64(previous)) / float64(previous)) * 100
}

func CalculateTrendingScore(views, likes, comments, shares int64, createdAt time.Time) float64 {
	// Basic trending algorithm considering engagement and recency
	now := time.Now()
	hoursSinceCreation := now.Sub(createdAt).Hours()

	if hoursSinceCreation <= 0 {
		hoursSinceCreation = 1
	}

	// Weight different engagement metrics
	engagementScore := float64(views)*0.3 + float64(likes)*2.0 + float64(comments)*3.0 + float64(shares)*4.0

	// Time decay factor (newer content gets higher score)
	timeDecay := 1.0 / (hoursSinceCreation / 24.0) // Decay based on days

	// Calculate final trending score
	trendingScore := engagementScore * timeDecay

	return trendingScore
}

func CalculatePerformanceScore(views, likes, comments, shares int64) float64 {
	// Calculate a weighted performance score
	if views == 0 {
		return 0
	}

	likeRatio := float64(likes) / float64(views)
	commentRatio := float64(comments) / float64(views)
	shareRatio := float64(shares) / float64(views)

	// Weight the different ratios (shares are most valuable, then comments, then likes)
	score := (likeRatio * 10) + (commentRatio * 30) + (shareRatio * 60)

	return score * 100 // Scale to 0-100 range
}
