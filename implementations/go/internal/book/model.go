package book

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type book struct {
	ID        bson.ObjectID `bson:"_id" json:"id"`
	CreatorID bson.ObjectID `bson:"creatorId" json:"creatorId"`
	Date      time.Time     `bson:"date" json:"date"`
	Metadata  metadata      `bson:"metadata" json:"metadata"`
	Rating    int           `bson:"rating" json:"rating"`
	Notes     string        `bson:"notes" json:"notes"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type metadata struct {
	ID          string `bson:"id" json:"id"`
	Type        string `bson:"type" json:"type"`
	Source      string `bson:"source" json:"source"`
	Title       string `bson:"title" json:"title"`
	Author      string `bson:"author" json:"author"`
	ReleaseDate string `bson:"release_date" json:"release_date"`
	Genre       string `bson:"genre" json:"genre"`
	Overview    string `bson:"overview" json:"overview"`
	Thumbnail   string `bson:"thumbnail" json:"thumbnail"`
	ISBN        []isbn `bson:"isbn" json:"isbn"`
	PageCount   int    `bson:"page_count" json:"page_count"`
}

type isbn struct {
	Type       string `bson:"type" json:"type"`
	Identifier string `bson:"identifier" json:"identifier"`
}

type createBookPayload struct {
	Date     time.Time `bson:"date" json:"date"`
	Metadata metadata  `bson:"metadata" json:"metadata"`
	Rating   int       `bson:"rating" json:"rating"`
	Notes    string    `bson:"notes" json:"notes"`
}

type updatePayload[T any] struct {
	Payload   T         `bson:",inline"`
	UpdatedAt time.Time `bson:"updatedAt"`
}

type updateBookPayload struct {
	Date     *time.Time `bson:"date,omitempty" json:"date,omitempty"`
	Metadata *metadata  `bson:"metadata,omitempty" json:"metadata,omitempty"`
	Rating   int        `bson:"rating,omitempty" json:"rating,omitempty"`
	Notes    *string    `bson:"notes,omitempty" json:"notes,omitempty"`
}
