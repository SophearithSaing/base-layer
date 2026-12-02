package book

import (
	"baselayer/internal/auth"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type bookRepository interface {
	create(context.Context, book) (string, error)
	bulkCreate(context.Context, []book) ([]string, error)
	getByID(context.Context, string) (*book, error)
	search(context.Context, bson.M, bson.D) (*[]book, error)
	update(context.Context, bson.M, bson.M) (*book, error)
}

type service struct {
	repo bookRepository
}

func NewService(repo bookRepository) *service {
	return &service{repo: repo}
}

func (s *service) createBook(ctx context.Context, payload createBookPayload) (string, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return "", err
	}
	now := time.Now()
	book := book{
		ID:        bson.NewObjectID(),
		CreatorID: userID,
		Date:      payload.Date,
		Metadata:  payload.Metadata,
		Rating:    payload.Rating,
		Notes:     payload.Notes,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return s.repo.create(ctx, book)
}

func (s *service) listBooks(ctx context.Context) (*[]book, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"creatorId": userID}
	sort := bson.D{{Key: "createdAt", Value: -1}}
	return s.repo.search(ctx, filter, sort)
}

func (s *service) bulkCreateBooks(ctx context.Context, payloads []createBookPayload) ([]string, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	if len(payloads) == 0 {
		return nil, ErrEmptyBookBulk
	}
	now := time.Now()
	books := make([]book, len(payloads))
	for i, payload := range payloads {
		if payload.Rating == 0 {
			return nil, fmt.Errorf("book %d: %w", i+1, ErrInvalidRating)
		}
		books[i] = book{
			ID:        bson.NewObjectID(),
			CreatorID: userID,
			Date:      payload.Date,
			Metadata:  payload.Metadata,
			Rating:    payload.Rating,
			Notes:     payload.Notes,
			CreatedAt: now,
			UpdatedAt: now,
		}
	}
	return s.repo.bulkCreate(ctx, books)
}

func (s *service) getBookByID(ctx context.Context, id string) (*book, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	book, err := s.repo.getByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if book.CreatorID != userID {
		return nil, ErrUserDontHavePermissionToView
	}
	return book, nil
}

func (s *service) updateBook(ctx context.Context, id string, payload updateBookPayload) (*book, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	filter := bson.M{
		"_id":       objectID,
		"creatorId": userID,
	}
	update := updatePayload[updateBookPayload]{
		Payload:   payload,
		UpdatedAt: time.Now(),
	}
	return s.repo.update(ctx, filter, bson.M{"$set": update})
}

func currentUserID(ctx context.Context) (bson.ObjectID, error) {
	rawID, err := auth.CurrentUserID(ctx)
	if err != nil {
		return bson.NilObjectID, err
	}
	objectID, err := bson.ObjectIDFromHex(rawID)
	if err != nil {
		return bson.NilObjectID, err
	}
	return objectID, nil
}
