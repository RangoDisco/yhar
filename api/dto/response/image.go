package response

import "github.com/rangodisco/yhar/api/models"

type Image struct {
	ID   int64  `json:"id"`
	Path string `json:"path"`
}

func NewImage(image models.Image) *Image {
	return &Image{
		ID:   image.ID,
		Path: image.Path,
	}
}
