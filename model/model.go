package model

import (
	"time"
)

type Response struct {
	StatusCode int    `json:"status"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
}

type Category struct {
	Id        uint      `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Product struct {
	Id          uint      `json:"id"`
	Name        string    `json:"name"`
	Category    Category  `json:"category"`
	Stock       int       `json:"stock"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
