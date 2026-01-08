package bumble

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"

	"github.com/nfnt/resize"
	"github.com/pkg/errors"
	"github.com/unixpickle/essentials"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// TestDependencyIntegration is a self-contained test suite that verifies
// all upgraded dependencies work correctly together.
func TestDependencyIntegration(t *testing.T) {
	t.Run("PkgErrors", testPkgErrors)
	t.Run("Essentials", testEssentials)
	t.Run("Resize", testResize)
	t.Run("MongoDriver", testMongoDriver)
}

// testPkgErrors verifies github.com/pkg/errors works correctly
func testPkgErrors(t *testing.T) {
	t.Run("Wrap", func(t *testing.T) {
		baseErr := errors.New("base error")
		wrapped := errors.Wrap(baseErr, "context")

		if wrapped == nil {
			t.Fatal("wrapped error should not be nil")
		}
		if wrapped.Error() != "context: base error" {
			t.Errorf("unexpected error message: %s", wrapped.Error())
		}
	})

	t.Run("Cause", func(t *testing.T) {
		baseErr := errors.New("base error")
		wrapped := errors.Wrap(baseErr, "layer1")
		wrapped = errors.Wrap(wrapped, "layer2")

		cause := errors.Cause(wrapped)
		if cause != baseErr {
			t.Errorf("cause should be base error, got: %v", cause)
		}
	})

	t.Run("WrapNil", func(t *testing.T) {
		wrapped := errors.Wrap(nil, "context")
		if wrapped != nil {
			t.Error("wrapping nil should return nil")
		}
	})

	t.Run("Errorf", func(t *testing.T) {
		err := errors.Errorf("error with %s", "format")
		if err.Error() != "error with format" {
			t.Errorf("unexpected error message: %s", err.Error())
		}
	})
}

// testEssentials verifies github.com/unixpickle/essentials works correctly
func testEssentials(t *testing.T) {
	t.Run("VoodooSort", func(t *testing.T) {
		values := []int{3, 1, 4, 1, 5, 9, 2, 6}
		labels := []string{"a", "b", "c", "d", "e", "f", "g", "h"}

		essentials.VoodooSort(values, func(i, j int) bool {
			return values[i] < values[j]
		}, labels)

		// Verify values are sorted
		for i := 1; i < len(values); i++ {
			if values[i-1] > values[i] {
				t.Errorf("values not sorted at index %d: %d > %d", i, values[i-1], values[i])
			}
		}

		// Verify labels followed the sort
		expectedLabels := []string{"b", "d", "g", "a", "c", "e", "h", "f"}
		for i, label := range labels {
			if label != expectedLabels[i] {
				t.Errorf("label mismatch at %d: got %s, want %s", i, label, expectedLabels[i])
			}
		}
	})

	t.Run("Contains", func(t *testing.T) {
		slice := []string{"apple", "banana", "cherry"}

		if !essentials.Contains(slice, "banana") {
			t.Error("Contains should find 'banana'")
		}
		if essentials.Contains(slice, "grape") {
			t.Error("Contains should not find 'grape'")
		}
	})

	t.Run("MaxMinInt", func(t *testing.T) {
		max := essentials.MaxInt(1, 5, 3, 9, 2)
		if max != 9 {
			t.Errorf("MaxInt: got %d, want 9", max)
		}

		min := essentials.MinInt(1, 5, 3, 9, 2)
		if min != 1 {
			t.Errorf("MinInt: got %d, want 1", min)
		}
	})

	t.Run("Reverse", func(t *testing.T) {
		slice := []int{1, 2, 3, 4, 5}
		essentials.Reverse(slice)
		expected := []int{5, 4, 3, 2, 1}
		for i, v := range slice {
			if v != expected[i] {
				t.Errorf("Reverse: index %d got %d, want %d", i, v, expected[i])
			}
		}
	})

	t.Run("AbsInt", func(t *testing.T) {
		if essentials.AbsInt(-5) != 5 {
			t.Error("AbsInt(-5) should be 5")
		}
		if essentials.AbsInt(5) != 5 {
			t.Error("AbsInt(5) should be 5")
		}
	})
}

// testResize verifies github.com/nfnt/resize works correctly
func testResize(t *testing.T) {
	t.Run("Thumbnail", func(t *testing.T) {
		// Create a test image (100x200 pixels)
		img := image.NewRGBA(image.Rect(0, 0, 100, 200))
		for x := 0; x < 100; x++ {
			for y := 0; y < 200; y++ {
				img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 128, A: 255})
			}
		}

		// Resize to max 50x50 while maintaining aspect ratio
		resized := resize.Thumbnail(50, 50, img, resize.Bilinear)

		bounds := resized.Bounds()
		width := bounds.Max.X - bounds.Min.X
		height := bounds.Max.Y - bounds.Min.Y

		// Should maintain aspect ratio (1:2), so 25x50
		if width != 25 || height != 50 {
			t.Errorf("unexpected dimensions: got %dx%d, want 25x50", width, height)
		}
	})

	t.Run("Resize", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 100, 100))
		resized := resize.Resize(50, 50, img, resize.Lanczos3)

		bounds := resized.Bounds()
		if bounds.Max.X != 50 || bounds.Max.Y != 50 {
			t.Errorf("unexpected dimensions: got %dx%d, want 50x50",
				bounds.Max.X, bounds.Max.Y)
		}
	})

	t.Run("EncodeDecodeCycle", func(t *testing.T) {
		// Create image
		img := image.NewRGBA(image.Rect(0, 0, 64, 64))
		for x := 0; x < 64; x++ {
			for y := 0; y < 64; y++ {
				img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
			}
		}

		// Encode to PNG
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatalf("failed to encode PNG: %v", err)
		}

		// Decode and resize
		decoded, _, err := image.Decode(&buf)
		if err != nil {
			t.Fatalf("failed to decode PNG: %v", err)
		}

		resized := resize.Thumbnail(32, 32, decoded, resize.Bilinear)
		bounds := resized.Bounds()
		if bounds.Max.X != 32 || bounds.Max.Y != 32 {
			t.Errorf("unexpected dimensions after cycle: %dx%d",
				bounds.Max.X, bounds.Max.Y)
		}
	})
}

// testMongoDriver verifies go.mongodb.org/mongo-driver works correctly
func testMongoDriver(t *testing.T) {
	t.Run("ClientOptions", func(t *testing.T) {
		// Test that client options can be created and configured
		opts := options.Client().
			ApplyURI("mongodb://localhost:27017").
			SetConnectTimeout(5 * time.Second).
			SetServerSelectionTimeout(5 * time.Second)

		if opts == nil {
			t.Fatal("client options should not be nil")
		}
	})

	t.Run("BSONMarshal", func(t *testing.T) {
		// Test BSON marshaling/unmarshaling
		type TestDoc struct {
			ID   string `bson:"id"`
			Name string `bson:"name"`
			Age  int    `bson:"age"`
		}

		doc := TestDoc{ID: "123", Name: "Test User", Age: 25}

		// Marshal to BSON
		data, err := bson.Marshal(doc)
		if err != nil {
			t.Fatalf("failed to marshal BSON: %v", err)
		}

		// Unmarshal back
		var decoded TestDoc
		if err := bson.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("failed to unmarshal BSON: %v", err)
		}

		if decoded.ID != doc.ID || decoded.Name != doc.Name || decoded.Age != doc.Age {
			t.Errorf("BSON round-trip failed: got %+v, want %+v", decoded, doc)
		}
	})

	t.Run("BSONDocument", func(t *testing.T) {
		// Test bson.D construction (used throughout the codebase)
		filter := bson.D{{Key: "id", Value: "test123"}}

		if len(filter) != 1 {
			t.Errorf("filter should have 1 element, got %d", len(filter))
		}
		if filter[0].Key != "id" || filter[0].Value != "test123" {
			t.Error("filter element mismatch")
		}
	})

	t.Run("BSONComplexDocument", func(t *testing.T) {
		// Test complex nested BSON documents
		doc := bson.D{
			{Key: "name", Value: "test"},
			{Key: "nested", Value: bson.D{
				{Key: "field1", Value: 123},
				{Key: "field2", Value: "value"},
			}},
			{Key: "array", Value: bson.A{"a", "b", "c"}},
		}

		data, err := bson.Marshal(doc)
		if err != nil {
			t.Fatalf("failed to marshal complex BSON: %v", err)
		}

		var decoded bson.D
		if err := bson.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("failed to unmarshal complex BSON: %v", err)
		}

		if len(decoded) != 3 {
			t.Errorf("decoded should have 3 elements, got %d", len(decoded))
		}
	})

	t.Run("IndexOptions", func(t *testing.T) {
		// Test index options creation (used in setup_indexes)
		opts := options.Index().SetUnique(true)
		if opts == nil {
			t.Fatal("index options should not be nil")
		}
	})

	t.Run("FindOneAndReplaceOptions", func(t *testing.T) {
		// Test FindOneAndReplace options (used in db.go)
		opts := options.FindOneAndReplace().SetUpsert(true)
		if opts == nil {
			t.Fatal("FindOneAndReplace options should not be nil")
		}
	})

	t.Run("ContextTimeout", func(t *testing.T) {
		// Test context with timeout (pattern used throughout codebase)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		select {
		case <-ctx.Done():
			t.Error("context should not be done yet")
		default:
			// Expected
		}
	})

	// Integration test with actual MongoDB (skip if not available)
	t.Run("LiveConnection", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		client, err := mongo.Connect(ctx, options.Client().
			ApplyURI("mongodb://localhost:27017").
			SetServerSelectionTimeout(1*time.Second))
		if err != nil {
			t.Skipf("MongoDB not available: %v", err)
			return
		}
		defer client.Disconnect(context.Background())

		// Try to ping
		if err := client.Ping(ctx, nil); err != nil {
			t.Skipf("MongoDB not responding: %v", err)
			return
		}

		// If we get here, MongoDB is available - run actual integration tests
		db := client.Database("bumble_test_integration")
		defer db.Drop(context.Background())

		coll := db.Collection("test_users")

		// Test insert
		doc := bson.D{
			{Key: "id", Value: "test-user-1"},
			{Key: "name", Value: "Integration Test"},
			{Key: "age", Value: 30},
		}

		_, err = coll.InsertOne(ctx, doc)
		if err != nil {
			t.Fatalf("failed to insert: %v", err)
		}

		// Test find
		var result bson.M
		err = coll.FindOne(ctx, bson.D{{Key: "id", Value: "test-user-1"}}).Decode(&result)
		if err != nil {
			t.Fatalf("failed to find: %v", err)
		}

		if result["name"] != "Integration Test" {
			t.Errorf("unexpected name: %v", result["name"])
		}

		// Test FindOneAndReplace with upsert (pattern from db.go)
		err = coll.FindOneAndReplace(ctx,
			bson.D{{Key: "id", Value: "test-user-2"}},
			bson.D{
				{Key: "id", Value: "test-user-2"},
				{Key: "name", Value: "Upserted User"},
			},
			options.FindOneAndReplace().SetUpsert(true)).Err()

		// FindOneAndReplace returns ErrNoDocuments on upsert of new doc
		if err != nil && err != mongo.ErrNoDocuments {
			t.Fatalf("failed to upsert: %v", err)
		}

		// Verify upsert worked
		err = coll.FindOne(ctx, bson.D{{Key: "id", Value: "test-user-2"}}).Decode(&result)
		if err != nil {
			t.Fatalf("failed to find upserted doc: %v", err)
		}

		// Test index creation (pattern from setup_indexes)
		_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys:    bson.D{{Key: "id", Value: 1}},
			Options: options.Index().SetUnique(true),
		})
		if err != nil {
			t.Fatalf("failed to create index: %v", err)
		}

		t.Log("Live MongoDB integration tests passed")
	})
}

// TestUserStructBSON verifies the User struct works correctly with BSON
func TestUserStructBSON(t *testing.T) {
	user := User{
		ID:            "user123",
		Name:          "Test User",
		Age:           25,
		Gender:        1,
		Verified:      true,
		DistanceLong:  "10 miles away",
		DistanceShort: "10 mi",
		Location:      "New York, NY",
		Albums: []*Album{
			{
				UID:     "album1",
				Name:    "Main",
				Caption: "My photos",
				Photos: []*Photo{
					{
						ID:              "photo1",
						PreviewURL:      "//example.com/preview.jpg",
						LargeURL:        "//example.com/large.jpg",
						FaceTopLeft:     [2]int{10, 20},
						FaceBottomRight: [2]int{100, 200},
						Width:           800,
						Height:          600,
					},
				},
			},
		},
		ProfileFields: []*ProfileField{
			{ID: "aboutme_text", Type: 1, Name: "About Me", DisplayValue: "Hello world"},
		},
	}

	// Marshal to BSON
	data, err := bson.Marshal(user)
	if err != nil {
		t.Fatalf("failed to marshal User: %v", err)
	}

	// Unmarshal back
	var decoded User
	if err := bson.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal User: %v", err)
	}

	// Verify fields
	if decoded.ID != user.ID {
		t.Errorf("ID mismatch: got %s, want %s", decoded.ID, user.ID)
	}
	if decoded.Name != user.Name {
		t.Errorf("Name mismatch: got %s, want %s", decoded.Name, user.Name)
	}
	if decoded.Age != user.Age {
		t.Errorf("Age mismatch: got %d, want %d", decoded.Age, user.Age)
	}
	if decoded.Verified != user.Verified {
		t.Errorf("Verified mismatch: got %v, want %v", decoded.Verified, user.Verified)
	}
	if decoded.Location != user.Location {
		t.Errorf("Location mismatch: got %s, want %s", decoded.Location, user.Location)
	}
	if len(decoded.Albums) != 1 {
		t.Fatalf("Albums length mismatch: got %d, want 1", len(decoded.Albums))
	}
	if len(decoded.Albums[0].Photos) != 1 {
		t.Fatalf("Photos length mismatch: got %d, want 1", len(decoded.Albums[0].Photos))
	}
	if decoded.Albums[0].Photos[0].ID != "photo1" {
		t.Errorf("Photo ID mismatch: got %s, want photo1", decoded.Albums[0].Photos[0].ID)
	}
}

// TestLocationStructBSON verifies the Location struct works correctly with BSON
func TestLocationStructBSON(t *testing.T) {
	loc := Location{
		Name:        "New York, NY",
		Lat:         40.7128,
		Lon:         -74.0060,
		CountryCode: "us",
	}

	data, err := bson.Marshal(loc)
	if err != nil {
		t.Fatalf("failed to marshal Location: %v", err)
	}

	var decoded Location
	if err := bson.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal Location: %v", err)
	}

	if decoded.Name != loc.Name {
		t.Errorf("Name mismatch: got %s, want %s", decoded.Name, loc.Name)
	}
	if decoded.Lat != loc.Lat {
		t.Errorf("Lat mismatch: got %f, want %f", decoded.Lat, loc.Lat)
	}
	if decoded.Lon != loc.Lon {
		t.Errorf("Lon mismatch: got %f, want %f", decoded.Lon, loc.Lon)
	}
	if decoded.CountryCode != loc.CountryCode {
		t.Errorf("CountryCode mismatch: got %s, want %s", decoded.CountryCode, loc.CountryCode)
	}
}

// TestPhotoStructBSON verifies the Photo struct works correctly with BSON
func TestPhotoStructBSON(t *testing.T) {
	photo := Photo{
		ID:              "photo123",
		PreviewURL:      "//cdn.example.com/preview/123.jpg",
		LargeURL:        "//cdn.example.com/large/123.jpg",
		FaceTopLeft:     [2]int{50, 100},
		FaceBottomRight: [2]int{200, 350},
		Width:           1920,
		Height:          1080,
	}

	data, err := bson.Marshal(photo)
	if err != nil {
		t.Fatalf("failed to marshal Photo: %v", err)
	}

	var decoded Photo
	if err := bson.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal Photo: %v", err)
	}

	if decoded.ID != photo.ID {
		t.Errorf("ID mismatch: got %s, want %s", decoded.ID, photo.ID)
	}
	if decoded.FaceTopLeft != photo.FaceTopLeft {
		t.Errorf("FaceTopLeft mismatch: got %v, want %v", decoded.FaceTopLeft, photo.FaceTopLeft)
	}
	if decoded.FaceBottomRight != photo.FaceBottomRight {
		t.Errorf("FaceBottomRight mismatch: got %v, want %v", decoded.FaceBottomRight, photo.FaceBottomRight)
	}
	if decoded.Width != photo.Width || decoded.Height != photo.Height {
		t.Errorf("Dimensions mismatch: got %dx%d, want %dx%d",
			decoded.Width, decoded.Height, photo.Width, photo.Height)
	}
}

// TestErrorWrappingPatterns tests the error wrapping patterns used in the codebase
func TestErrorWrappingPatterns(t *testing.T) {
	// Simulate the pattern used in db.go
	simulateDBError := func() error {
		innerErr := errors.New("connection refused")
		return errors.Wrap(innerErr, "add user")
	}

	err := simulateDBError()
	if err == nil {
		t.Fatal("expected error")
	}

	// Verify error message format matches expected pattern
	expected := "add user: connection refused"
	if err.Error() != expected {
		t.Errorf("error message mismatch: got %q, want %q", err.Error(), expected)
	}

	// Verify cause extraction works
	cause := errors.Cause(err)
	if cause.Error() != "connection refused" {
		t.Errorf("cause mismatch: got %q, want %q", cause.Error(), "connection refused")
	}
}
