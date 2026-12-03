package models

type CreateAdvertisementRequest struct {
	Title       string
	Description string
	Price       *float64
	Quantity    *int
	PhotoPaths  []string
}

type UpdateAdvertisementRequest struct {
	Title       *string  `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	Quantity    *int     `json:"quantity,omitempty"`
}
