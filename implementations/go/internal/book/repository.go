package book

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type repository struct {
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) *repository {
	return &repository{collection: db.Collection("books")}
}

func (r *repository) create(ctx context.Context, book book) (string, error) {
	result, err := r.collection.InsertOne(ctx, book)
	if err != nil {
		return "", err
	}
	return getStringID(result.InsertedID)
}

func (r *repository) getByID(ctx context.Context, id string) (*book, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"_id": objectID}
	var book book
	err = r.collection.FindOne(ctx, filter).Decode(&book)
	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *repository) bulkCreate(ctx context.Context, books []book) ([]string, error) {
	result, err := r.collection.InsertMany(ctx, books, options.InsertMany().SetOrdered(true))
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(result.InsertedIDs))
	for i, rawID := range result.InsertedIDs {
		id, err := getStringID(rawID)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

func (r *repository) search(ctx context.Context, filter bson.M, sort bson.D) (*[]book, error) {
	opts := options.Find().SetSort(sort)
	var books []book
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	err = cursor.All(ctx, &books)
	if err != nil {
		return nil, err
	}
	return &books, nil
}

func (r *repository) update(ctx context.Context, filter bson.M, update bson.M) (*book, error) {
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var book book
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&book)
	if err != nil {
		return nil, err
	}
	return &book, nil
}

func getStringID(raw any) (string, error) {
	objectID, ok := raw.(bson.ObjectID)
	if !ok {
		return "", ErrInvalidID
	}
	return objectID.Hex(), nil
}
