package book

import (
	"baselayer/internal/api"
	"baselayer/internal/auth"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const sampleBook = `{
	"id": "local-1796218200000000",
	"date": "2026-12-01T12:00:00.000Z",
	"createdAt": "2026-12-01T14:30:00.000Z",
	"rating": 8,
	"notes": "A thoughtful read.\nWould read again.",
	"metadata": {
		"id": "google-books-volume-id",
		"type": "book",
		"source": "google-books",
		"title": "The Midnight Library",
		"author": "Matt Haig",
		"release_date": "2020",
		"genre": "Fantasy",
		"overview": "Book description as plain text.",
		"thumbnail": "https://books.google.com/books/content?...",
		"isbn": [{"type": "ISBN_13", "identifier": "9780525559474"}],
		"page_count": 304
	}
}`

type stubRepository struct {
	createFn     func(context.Context, book) (string, error)
	bulkCreateFn func(context.Context, []book) ([]string, error)
	getByIDFn    func(context.Context, string) (*book, error)
	searchFn     func(context.Context, bson.M, bson.D) (*[]book, error)
	updateFn     func(context.Context, bson.M, bson.M) (*book, error)
}

func (r *stubRepository) create(ctx context.Context, b book) (string, error) {
	return r.createFn(ctx, b)
}

func (r *stubRepository) bulkCreate(ctx context.Context, books []book) ([]string, error) {
	return r.bulkCreateFn(ctx, books)
}

func (r *stubRepository) getByID(ctx context.Context, id string) (*book, error) {
	return r.getByIDFn(ctx, id)
}

func (r *stubRepository) search(ctx context.Context, filter bson.M, sort bson.D) (*[]book, error) {
	return r.searchFn(ctx, filter, sort)
}

func (r *stubRepository) update(ctx context.Context, filter, update bson.M) (*book, error) {
	return r.updateFn(ctx, filter, update)
}

func testMux(repo bookRepository) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(NewService(repo)), auth.NewAuthMiddleware(auth.NewJWTProvider("book-test-secret")))
	return mux
}

func request(t *testing.T, mux *http.ServeMux, userID, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if userID != "" {
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		}).SignedString([]byte("book-test-secret"))
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, want, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q", got)
	}
}

func TestCreateBook(t *testing.T) {
	userID := bson.NewObjectID()
	before := time.Now()
	called := false
	repo := &stubRepository{createFn: func(ctx context.Context, b book) (string, error) {
		called = true
		if b.ID.IsZero() || b.CreatorID != userID {
			t.Fatalf("invalid identity: %+v", b)
		}
		if b.CreatedAt.Before(before) || !b.CreatedAt.Equal(b.UpdatedAt) {
			t.Fatalf("timestamps must be server-generated: %+v", b)
		}
		var want createBookPayload
		if err := json.Unmarshal([]byte(sampleBook), &want); err != nil {
			t.Fatal(err)
		}
		if !b.Date.Equal(want.Date) || b.Rating != want.Rating || b.Notes != want.Notes || !reflect.DeepEqual(b.Metadata, want.Metadata) {
			t.Fatalf("sample fields not preserved: %+v", b)
		}
		return b.ID.Hex(), nil
	}}
	rec := request(t, testMux(repo), userID.Hex(), "POST", "/books/create", sampleBook)
	assertStatus(t, rec, http.StatusCreated)
	var response api.GenericCreatedResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if !called || response.Message != "book created" {
		t.Fatalf("unexpected response: %+v", response)
	}
	if _, err := bson.ObjectIDFromHex(response.ID); err != nil {
		t.Fatal(err)
	}
}

func TestBookMetadataBSONRoundTrip(t *testing.T) {
	var payload createBookPayload
	if err := json.Unmarshal([]byte(sampleBook), &payload); err != nil {
		t.Fatal(err)
	}
	data, err := bson.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var raw bson.M
	if err := bson.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	metadataData, err := bson.Marshal(raw["metadata"])
	if err != nil {
		t.Fatal(err)
	}
	var fields bson.M
	if err := bson.Unmarshal(metadataData, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["release_date"] != "2020" || fields["page_count"] != int32(304) {
		t.Fatalf("unexpected metadata keys: %+v", fields)
	}
	var got createBookPayload
	if err := bson.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, payload) {
		t.Fatalf("BSON round trip changed book: %+v", got)
	}
}

func TestBulkCreateBooks(t *testing.T) {
	userID := bson.NewObjectID()
	var saved []book
	repo := &stubRepository{bulkCreateFn: func(ctx context.Context, books []book) ([]string, error) {
		saved = books
		ids := make([]string, len(books))
		for i, b := range books {
			ids[i] = b.ID.Hex()
			if b.CreatorID != userID || b.Notes != "A thoughtful read.\nWould read again." || b.Metadata.PageCount != 304 {
				t.Fatalf("sample fields not preserved: %+v", b)
			}
			if b.CreatedAt.IsZero() || !b.CreatedAt.Equal(b.UpdatedAt) || !b.CreatedAt.Equal(books[0].CreatedAt) {
				t.Fatalf("unexpected bulk timestamps: %+v", b)
			}
		}
		return ids, nil
	}}
	rec := request(t, testMux(repo), userID.Hex(), "POST", "/books/bulk/create", "["+sampleBook+","+sampleBook+"]")
	assertStatus(t, rec, http.StatusCreated)
	var response api.GenericBulkCreatedResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(saved) != 2 || saved[0].ID == saved[1].ID || !reflect.DeepEqual(response.IDs, []string{saved[0].ID.Hex(), saved[1].ID.Hex()}) || response.Message != "books created" {
		t.Fatalf("unexpected bulk response: %+v", response)
	}
}

func TestBulkCreateBooksRejectsInvalidInputBeforeWriting(t *testing.T) {
	for _, tc := range []struct {
		name   string
		body   string
		status int
	}{
		{"empty", "[]", 500},
		{"null", "null", 500},
		{"missing rating", "[{}]", 500},
		{"later invalid rating", "[" + sampleBook + `,{"rating":0}]`, 500},
		{"malformed JSON", "[", 400},
		{"object", "{}", 400},
		{"invalid date", `[{"date":"2026","rating":8}]`, 400},
		{"numeric metadata ID", `[{"metadata":{"id":123},"rating":8}]`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A repository call would panic: all validation must precede writes.
			rec := request(t, testMux(&stubRepository{}), bson.NewObjectID().Hex(), "POST", "/books/bulk/create", tc.body)
			assertStatus(t, rec, tc.status)
		})
	}
}

func TestListBooks(t *testing.T) {
	userID := bson.NewObjectID()
	for _, books := range [][]book{nil, {{ID: bson.NewObjectID(), CreatorID: userID, Notes: "Read again"}}} {
		repo := &stubRepository{searchFn: func(ctx context.Context, filter bson.M, sort bson.D) (*[]book, error) {
			if !reflect.DeepEqual(filter, bson.M{"creatorId": userID}) || !reflect.DeepEqual(sort, bson.D{{Key: "createdAt", Value: -1}}) {
				t.Fatalf("unexpected query: %v, %v", filter, sort)
			}
			return &books, nil
		}}
		rec := request(t, testMux(repo), userID.Hex(), "GET", "/books", "")
		assertStatus(t, rec, http.StatusOK)
		var got []book
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, books) {
			t.Fatalf("books = %+v, want %+v", got, books)
		}
	}
}

func TestGetBookOwnership(t *testing.T) {
	userID := bson.NewObjectID()
	bookID := bson.NewObjectID()
	for _, tc := range []struct {
		name    string
		creator bson.ObjectID
		err     error
		status  int
	}{
		{"owner", userID, nil, 200},
		{"other user", bson.NewObjectID(), nil, 500},
		{"missing", userID, mongo.ErrNoDocuments, 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &stubRepository{getByIDFn: func(ctx context.Context, id string) (*book, error) {
				if id != bookID.Hex() {
					t.Fatalf("id = %q", id)
				}
				if tc.err != nil {
					return nil, tc.err
				}
				return &book{ID: bookID, CreatorID: tc.creator, Notes: "Private notes"}, nil
			}}
			rec := request(t, testMux(repo), userID.Hex(), "GET", "/books/"+bookID.Hex(), "")
			assertStatus(t, rec, tc.status)
			if tc.status != 200 && strings.Contains(rec.Body.String(), "Private notes") {
				t.Fatal("private book exposed")
			}
		})
	}
}

func TestUpdateBook(t *testing.T) {
	userID := bson.NewObjectID()
	bookID := bson.NewObjectID()
	for _, tc := range []struct {
		name string
		body string
		keys []string
	}{
		{"omitted", "{}", nil},
		{"null", `{"metadata":null,"date":null,"notes":null,"rating":null}`, nil},
		{"clear notes", `{"notes":""}`, []string{"notes"}},
		{"ignore zero rating", `{"rating":0}`, nil},
		{"all fields", `{"date":"2026-12-02T12:00:00Z","metadata":{"title":"New title"},"rating":9,"notes":"New notes"}`, []string{"date", "metadata", "rating", "notes"}},
		{"ignore protected fields", `{"id":"local-id","creatorId":"other","createdAt":"2000-01-01T00:00:00Z","updatedAt":"2000-01-01T00:00:00Z"}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := time.Now()
			called := false
			repo := &stubRepository{updateFn: func(ctx context.Context, filter, update bson.M) (*book, error) {
				called = true
				if !reflect.DeepEqual(filter, bson.M{"_id": bookID, "creatorId": userID}) {
					t.Fatalf("update not scoped to owner: %v", filter)
				}
				data, err := bson.Marshal(update["$set"])
				if err != nil {
					t.Fatal(err)
				}
				var fields bson.M
				if err := bson.Unmarshal(data, &fields); err != nil {
					t.Fatal(err)
				}
				if len(update) != 1 || len(fields) != len(tc.keys)+1 {
					t.Fatalf("unexpected update: %v", fields)
				}
				for _, key := range tc.keys {
					if _, ok := fields[key]; !ok {
						t.Fatalf("missing update field %s: %v", key, fields)
					}
				}
				if notes, ok := fields["notes"]; tc.name == "clear notes" && (!ok || notes != "") {
					t.Fatal("empty notes must be persisted")
				}
				if fields["updatedAt"].(bson.DateTime).Time().Before(before.Truncate(time.Millisecond)) {
					t.Fatal("updatedAt was not refreshed")
				}
				return &book{ID: bookID, CreatorID: userID}, nil
			}}
			rec := request(t, testMux(repo), userID.Hex(), "PATCH", "/books/"+bookID.Hex(), tc.body)
			assertStatus(t, rec, http.StatusOK)
			if !called {
				t.Fatal("update was not called")
			}
		})
	}
}

func TestUpdateBookRejectsInvalidIDAndJSON(t *testing.T) {
	for _, tc := range []struct{ id, body string }{
		{"local-id", "{}"},
		{bson.NewObjectID().Hex(), "{"},
	} {
		rec := request(t, testMux(&stubRepository{}), bson.NewObjectID().Hex(), "PATCH", "/books/"+tc.id, tc.body)
		assertStatus(t, rec, http.StatusInternalServerError)
	}
}

func TestBookRoutesRequireAuthentication(t *testing.T) {
	for _, route := range []struct{ method, path string }{
		{"POST", "/books/create"},
		{"POST", "/books/bulk/create"},
		{"GET", "/books"},
		{"GET", "/books/" + bson.NewObjectID().Hex()},
		{"PATCH", "/books/" + bson.NewObjectID().Hex()},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			rec := request(t, testMux(&stubRepository{}), "", route.method, route.path, "{}")
			assertStatus(t, rec, http.StatusUnauthorized)
		})
	}
}

func TestBookServiceRequiresIdentity(t *testing.T) {
	s := NewService(&stubRepository{})
	ctx := context.Background()
	_, createErr := s.createBook(ctx, createBookPayload{})
	_, bulkErr := s.bulkCreateBooks(ctx, nil)
	_, listErr := s.listBooks(ctx)
	_, getErr := s.getBookByID(ctx, bson.NewObjectID().Hex())
	_, updateErr := s.updateBook(ctx, bson.NewObjectID().Hex(), updateBookPayload{})
	for _, err := range []error{createErr, bulkErr, listErr, getErr, updateErr} {
		if !errors.Is(err, auth.ErrAuthIdentityMissing) {
			t.Fatalf("error = %v, want missing identity", err)
		}
	}
}

func TestGetStringID(t *testing.T) {
	id := bson.NewObjectID()
	if got, err := getStringID(id); err != nil || got != id.Hex() {
		t.Fatalf("getStringID = %q, %v", got, err)
	}
	if _, err := getStringID("local-id"); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("error = %v, want invalid ID", err)
	}
}
