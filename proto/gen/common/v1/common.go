// Package commonv1 contains shared message types used by all microservices.
package commonv1

import "time"

// User is the minimal user projection shared between services.
type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Pagination is the standard list-pagination envelope.
type Pagination struct {
	Page     int32 `json:"page"`
	PageSize int32 `json:"page_size"`
	Total    int64 `json:"total"`
}

// Error is a transport-agnostic error envelope.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Empty placeholder for void responses.
type Empty struct{}
