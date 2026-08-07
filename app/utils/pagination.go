package utils

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type paginatedResponse struct {
	Results  []json.RawMessage `json:"results"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Total    int               `json:"total"`
	Pages    int               `json:"pages"`
	Next     *string           `json:"next"`
	Previous *string           `json:"previous"`
}

func parsePagination(c *gin.Context) (page, pageSize int) {
	page, err := strconv.Atoi(c.Query("page"))
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err = strconv.Atoi(c.Query("page_size"))
	if err != nil || pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	return page, pageSize
}

func Paginate(c *gin.Context, items []json.RawMessage) {
	page, pageSize := parsePagination(c)

	total := len(items)
	pages := (total + pageSize - 1) / pageSize
	start := min((page-1)*pageSize, total)
	end := min(start+pageSize, total)

	var next, previous *string
	if page < pages {
		next = pageURL(c, page+1, pageSize)
	}
	if page > 1 {
		previous = pageURL(c, page-1, pageSize)
	}

	c.JSON(http.StatusOK, paginatedResponse{
		Results:  items[start:end],
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Pages:    pages,
		Next:     next,
		Previous: previous,
	})
}

// pageURL rebuilds the current request URL with page/page_size swapped to the given values.
func pageURL(c *gin.Context, page, pageSize int) *string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	}

	query := c.Request.URL.Query()
	query.Set("page", strconv.Itoa(page))
	query.Set("page_size", strconv.Itoa(pageSize))

	u := url.URL{
		Scheme:   scheme,
		Host:     c.Request.Host,
		Path:     c.Request.URL.Path,
		RawQuery: query.Encode(),
	}
	result := u.String()

	return &result
}
