package utils

import (
	"go-container/app/models"
	"encoding/json"
)

type AuthResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

type paginatedResponse struct {
	Results  []json.RawMessage `json:"results"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Total    int               `json:"total"`
	Pages    int               `json:"pages"`
	Next     *string           `json:"next"`
	Previous *string           `json:"previous"`
}