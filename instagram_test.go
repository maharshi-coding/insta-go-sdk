package instagram

import (
	"testing"
)

func TestValidateLocationID(t *testing.T) {
	sdk, err := NewSDK(Config{
		AccessToken: "test_token",
		IGUserID:    "test_ig_id",
	})
	if err != nil {
		t.Fatalf("NewSDK: %v", err)
	}

	tests := []struct {
		name      string
		locationID string
		wantError bool
	}{
		{"Valid location", "105646049475744", false},
		{"Empty location", "", false},
		{"Whitespace only", "   ", false},
		{"Invalid format - letters", "abc123", true},
		{"Invalid format - mixed", "105646049475744x", true},
		{"Invalid format - special", "105646049475-744", true},
		{"Valid with spaces around", "  105646049475744  ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := sdk.validateLocationID(tt.locationID)
			if (err != nil) != tt.wantError {
				t.Errorf("validateLocationID(%q) error = %v, wantError %v", tt.locationID, err, tt.wantError)
			}
		})
	}
}

func TestPost_LocationID_Field(t *testing.T) {
	// Ensure Post and CarouselPost can carry LocationID without breaking validation
	post := Post{
		ImageURL:   "https://example.com/photo.jpg",
		Caption:    "Test",
		Type:       MediaTypeImage,
		LocationID: "105646049475744",
	}
	if post.LocationID != "105646049475744" {
		t.Errorf("Post.LocationID = %q, want 105646049475744", post.LocationID)
	}

	carousel := CarouselPost{
		Items: []Post{
			{ImageURL: "https://example.com/1.jpg", Type: MediaTypeImage},
			{ImageURL: "https://example.com/2.jpg", Type: MediaTypeImage},
		},
		Caption:    "Carousel",
		LocationID: "105646049475744",
	}
	if carousel.LocationID != "105646049475744" {
		t.Errorf("CarouselPost.LocationID = %q, want 105646049475744", carousel.LocationID)
	}
}
