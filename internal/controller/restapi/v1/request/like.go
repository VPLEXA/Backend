package request

// LikeRequest -.
type LikeRequest struct {
	PostID int64 `json:"post_id" validate:"required,min=1,max=255" example:"1"`
} // @name v1.LikeRequest
