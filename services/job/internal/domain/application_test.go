package domain

import (
	"errors"
	"strings"
	"testing"
)

// TC-JOB-337: the pipeline moves forward (skips allowed), rejected ends any
// open status, offered and rejected are final.
func TestTC_JOB_337_StatusTransitions(t *testing.T) {
	ok := map[[2]ApplicationStatus]bool{
		{AppSubmitted, AppReviewed}:    true,
		{AppSubmitted, AppShortlisted}: true,
		{AppSubmitted, AppOffered}:     true,
		{AppReviewed, AppInterview}:    true,
		{AppInterview, AppOffered}:     true,
		{AppSubmitted, AppRejected}:    true,
		{AppInterview, AppRejected}:    true,
		{AppShortlisted, AppReviewed}:  false,
		{AppReviewed, AppReviewed}:     false,
		{AppReviewed, AppSubmitted}:    false,
		{AppOffered, AppRejected}:      false,
		{AppRejected, AppReviewed}:     false,
		{AppRejected, AppRejected}:     false,
		{AppOffered, AppOffered}:       false,
		{AppSubmitted, "hired"}:        false,
	}
	for pair, want := range ok {
		if got := pair[0].CanMoveTo(pair[1]); got != want {
			t.Errorf("%s -> %s = %v, want %v", pair[0], pair[1], got, want)
		}
	}
	if !AppOffered.Final() || !AppRejected.Final() || AppInterview.Final() {
		t.Fatal("final statuses")
	}
}

// TC-JOB-331: the cover letter and answers are bounded.
func TestTC_JOB_331_ApplyInputBounds(t *testing.T) {
	long := strings.Repeat("a", MaxCoverLetter)
	if err := ValidateApplyInput(&long, map[string]string{"q1": "ya"}); err != nil {
		t.Fatalf("bounds: %v", err)
	}
	tooLong := long + "b"
	var ve *ValidationError
	if err := ValidateApplyInput(&tooLong, nil); !errors.As(err, &ve) || ve.Fields[0].Field != "cover_letter" {
		t.Fatalf("long cover letter: %v", err)
	}
	many := map[string]string{}
	for i := range MaxAnswers + 1 {
		many[strings.Repeat("k", i+1)] = "v"
	}
	if err := ValidateApplyInput(nil, many); !errors.As(err, &ve) || ve.Fields[0].Field != "answers" {
		t.Fatalf("too many answers: %v", err)
	}
	if err := ValidateApplyInput(nil, map[string]string{"q": strings.Repeat("x", MaxAnswerValue+1)}); !errors.As(err, &ve) {
		t.Fatalf("long answer: %v", err)
	}
}
