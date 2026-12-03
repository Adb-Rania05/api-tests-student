package models

type AdvertisementResponse struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Price       float64         `json:"price"`
	Quantity    int             `json:"quantity"`
	UserID      string          `json:"user_id"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
	Photos      []PhotoResponse `json:"photos"`
	User        *UserResponse   `json:"user,omitempty"`
}

type AdvertisementCreateResponse = AdvertisementResponse

type PhotoResponse struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	AdID      string `json:"advertisement_id,omitempty"`
	SortOrder int    `json:"sort_order"`
	CreatedAt string `json:"created_at"`
}

type AdvertisementListResponse struct {
	Items      []AdvertisementResponse `json:"items"`
	HasNext    bool                    `json:"has_next"`
	Total      int                     `json:"total"`
	NextCursor string                  `json:"next_cursor,omitempty"`
}

type UserResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}
