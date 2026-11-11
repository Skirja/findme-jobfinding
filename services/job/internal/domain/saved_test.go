package domain

import (
	"errors"
	"strings"
	"testing"
)

// TC-JOB-354: a saved search needs a non-blank name of at most 100
// characters, a known frequency and a salary range that is not inverted.
func TestTC_JOB_354_SavedSearchValidate(t *testing.T) {
	lo, hi := int64(1_000_000), int64(5_000_000)
	ok := SavedSearch{Name: "Frontend", Frequency: AlertDaily, Filter: SearchFilter{SalaryMin: &lo, SalaryMax: &hi}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		s     SavedSearch
		field string
	}{
		"blank name":     {SavedSearch{Name: "  ", Frequency: AlertOff}, "name"},
		"long name":      {SavedSearch{Name: strings.Repeat("é", 101), Frequency: AlertOff}, "name"},
		"frequency":      {SavedSearch{Name: "x", Frequency: "hourly"}, "alert_frequency"},
		"inverted range": {SavedSearch{Name: "x", Frequency: AlertOff, Filter: SearchFilter{SalaryMin: &hi, SalaryMax: &lo}}, "filter_params.salary_min"},
	}
	for name, c := range cases {
		var ve *ValidationError
		if err := c.s.Validate(); !errors.As(err, &ve) || ve.Fields[0].Field != c.field {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

// TC-JOB-354: blank texts of a filter are no filter.
func TestTC_JOB_354_SearchFilterNormalize(t *testing.T) {
	city, blank := " Jakarta ", "  "
	f := SearchFilter{Q: "  frontend ", City: &city, Province: &blank}.Normalize()
	if f.Q != "frontend" || f.City == nil || *f.City != "Jakarta" || f.Province != nil {
		t.Fatalf("normalized = %+v", f)
	}
}
