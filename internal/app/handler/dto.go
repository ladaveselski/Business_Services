package handler

// CreateServiceInput — данные для ШАГА 1 (POST /api/business_services).
// Клиент присылает название и файлы. Цена и описание будут на шаге 2.
type CreateServiceInput struct {
	Price       int    `form:"price" binding:"gte=0"`
	Title       string `form:"title"`
	Description string `form:"description"`
	AvgTimeMin  int    `form:"avg_time_min" binding:"gte=0"`
}

// PublishInput — данные для ШАГА 2 (PUT /api/business_services/{id}/publish).
type PublishInput struct {
	Description string `form:"description"`
	Price       int    `form:"price" binding:"gte=0"`
	AvgTimeMin  int    `form:"avg_time_min" binding:"gte=0"`
}

// LikeInput — тело POST /api/business_services/{id}/like.
type LikeInput struct {
	Value int `json:"value" binding:"oneof=0 1"`
}

// ServiceResponse — то, что уходит клиенту.
type ServiceResponse struct {
	ID          int    `json:"id"`
	Status      string `json:"status"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	AvgTimeMin  int    `json:"avg_time_min"`
	AvgTimeStr  string `json:"avg_time_str"`
	ImageKey    string `json:"image_key"`
	VideoKey    string `json:"video_key"`
	ImageURL    string `json:"image_url"`
	VideoURL    string `json:"video_url"`
	LikesCount  int    `json:"likes_count"`

	CreatorID int  `json:"creator_id"`
	IsOwner   bool `json:"is_owner"`
	IsLiked   bool `json:"is_liked"`
}
