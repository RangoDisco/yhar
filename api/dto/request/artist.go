package request

type UpdateArtistInput struct {
	Name          *string `json:"name" binding:"omitempty,min=2,max=150"`
	ImageID       *int64  `json:"imageID" binding:"omitempty,gt=0"`
	MusicBrainzID *string `json:"musicBrainzID" binding:"omitempty,uuid4"`
}
