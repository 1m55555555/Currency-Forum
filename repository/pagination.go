package repository

import "exchangeapp/config"

type Pagination struct {
	Page  int   `json:"page"`
	Size  int   `json:"size"`
	Total int64 `json:"total"`
}

func NormalizePage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}

func NormalizePageSize(size int) int {
	defaultSize := 10
	maxSize := 50
	if config.AppConfig != nil {
		if config.AppConfig.Query.DefaultPageSize > 0 {
			defaultSize = config.AppConfig.Query.DefaultPageSize
		}
		if config.AppConfig.Query.MaxPageSize > 0 {
			maxSize = config.AppConfig.Query.MaxPageSize
		}
	}
	if size <= 0 {
		return defaultSize
	}
	if size > maxSize {
		return maxSize
	}
	return size
}
