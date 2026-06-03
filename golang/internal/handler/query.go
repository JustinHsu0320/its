package handler

import (
	"strconv"
	"strings"

	"github.com/anti-projects/its-backend/internal/repository"
	"github.com/gin-gonic/gin"
)

// reservedParams lists query parameter keys that are not field filters.
var reservedParams = map[string]bool{
	"page": true, "page_size": true, "order": true, "include_deleted": true, "q": true,
}

// parseQueryParams 解析 Supabase / PostgREST 式查詢參數：
//
//	?page= & page_size=        分頁（page_size 上限 100，由 service 再夾一次）
//	?order=col.desc            排序
//	?col=value                 精確比對（由各 EntityConfig.ExactFilters 套用）
//	?col.ilike=keyword         不分大小寫模糊（AND）
//	?col.gte= / ?col.lte=      範圍
//	?q=keyword                 跨 SearchFields 多欄 OR 模糊
func parseQueryParams(c *gin.Context) repository.QueryParams {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageSize > 100 {
		pageSize = 100
	}
	if page < 1 {
		page = 1
	}

	params := repository.QueryParams{
		Page:         page,
		PageSize:     pageSize,
		OrderBy:      c.Query("order"),
		Filters:      make(map[string]string),
		ILikeFilters: make(map[string]string),
		RangeFilters: make(map[string][2]string),
	}

	// Scan all query parameters for .ilike / .gte / .lte suffixes.
	for key, values := range c.Request.URL.Query() {
		if len(values) == 0 || reservedParams[key] {
			continue
		}
		val := values[0]
		if val == "" {
			continue
		}

		switch {
		case strings.HasSuffix(key, ".ilike"):
			field := strings.TrimSuffix(key, ".ilike")
			params.ILikeFilters[field] = val
		case strings.HasSuffix(key, ".gte"):
			field := strings.TrimSuffix(key, ".gte")
			r := params.RangeFilters[field]
			r[0] = val
			params.RangeFilters[field] = r
		case strings.HasSuffix(key, ".lte"):
			field := strings.TrimSuffix(key, ".lte")
			r := params.RangeFilters[field]
			r[1] = val
			params.RangeFilters[field] = r
		}
	}

	return params
}

// applySearchQ populates OrILikeFilters from the "q" query parameter across the given fields.
func applySearchQ(c *gin.Context, params *repository.QueryParams, searchFields []string) {
	q := c.Query("q")
	if q == "" || len(searchFields) == 0 {
		return
	}
	if params.OrILikeFilters == nil {
		params.OrILikeFilters = make(map[string]string)
	}
	for _, field := range searchFields {
		params.OrILikeFilters[field] = q
	}
}

// hasRole 檢查當前登入者（由 middleware.Auth 寫進 context 的 roles）是否含任一指定角色。
func hasRole(c *gin.Context, roles ...string) bool {
	raw, ok := c.Get("roles")
	if !ok {
		return false
	}
	userRoles, ok := raw.([]string)
	if !ok {
		return false
	}
	for _, ur := range userRoles {
		for _, r := range roles {
			if ur == r {
				return true
			}
		}
	}
	return false
}
