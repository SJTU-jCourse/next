package review_test

import (
	"errors"
	"testing"

	"jcourse/internal/domain/review"
	"jcourse/pkg/apperr"
)

func TestReviewValidateRating(t *testing.T) {
	for _, tc := range []struct {
		rating int
		want   error
	}{
		{0, apperr.ErrInvalidRating},
		{1, nil},
		{5, nil},
		{6, apperr.ErrInvalidRating},
	} {
		r := review.Review{Rating: tc.rating, Content: "课程内容充实"}
		if err := r.Validate(); !errors.Is(err, tc.want) {
			t.Errorf("rating %d: got %v, want %v", tc.rating, err, tc.want)
		}
	}
}
