package domain

import (
	"math"
	"time"
)

// DailyCounts are the day's counts of the GetDailyStats RPCs, stored in
// platform_stats.extra_stats (ERD §10.4, ADR-0030 §4).
type DailyCounts struct {
	NewUsers              int64
	NewUsersByRole        map[string]int64
	JobsPosted            int64
	ApplicationsSubmitted int64
	OrganizationsCreated  int64
	CompletedPayments     int64
	NewSubscriptions      int64
	// ActiveSubscriptions is live at the time of the run, in total and per
	// plan slug.
	ActiveSubscriptions       int64
	ActiveSubscriptionsByPlan map[string]int64
	PostCreditsSold           int64
}

// DailyStats is one platform_stats row: the live totals at the time of the
// run and the counts of StatDate.
type DailyStats struct {
	// StatDate is the UTC day at midnight UTC.
	StatDate           time.Time
	TotalUsers         int64
	TotalSeekers       int64
	TotalEmployers     int64
	TotalOrganizations int64
	TotalJobs          int64
	TotalActiveJobs    int64
	TotalApplications  int64
	RevenueIDR         int64
	Counts             DailyCounts
}

// Metric is a platform analytics series (FR-716).
type Metric string

// Metrics.
const (
	MetricUsers        Metric = "users"
	MetricJobs         Metric = "jobs"
	MetricApplications Metric = "applications"
	MetricRevenue      Metric = "revenue"
)

// Value is the day's figure of the metric (ADR-0030 §5).
func (m Metric) Value(s DailyStats) int64 {
	switch m {
	case MetricJobs:
		return s.Counts.JobsPosted
	case MetricApplications:
		return s.Counts.ApplicationsSubmitted
	case MetricRevenue:
		return s.RevenueIDR
	}
	return s.Counts.NewUsers
}

// Valid reports whether m is a known metric.
func (m Metric) Valid() bool {
	switch m {
	case MetricUsers, MetricJobs, MetricApplications, MetricRevenue:
		return true
	}
	return false
}

// Point is one date of a series; Value is nil for a date without a row.
type Point struct {
	Date  time.Time
	Value *int64
}

// Analytics is a daily series of one metric.
type Analytics struct {
	Metric    Metric
	StartDate time.Time
	EndDate   time.Time
	Total     int64
	Series    []Point
}

// MaxAnalyticsDays is the longest analytics range, in days (ADR-0030 §5).
const MaxAnalyticsDays = 366

// DefaultAnalyticsDays is the default range length (end − 29 days).
const DefaultAnalyticsDays = 30

// UTCDay is t's UTC calendar day at midnight UTC.
func UTCDay(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// GrowthRate compares the daily average of the current window with the one
// of the previous window, each over the days that have a row (ADR-0030 §6),
// as a percentage rounded to one decimal. It is nil when either window has
// no row or the previous one sums to 0, so a partly covered window does not
// inflate the figure.
func GrowthRate(current int64, currentRows int, previous int64, previousRows int) *float64 {
	if currentRows == 0 || previousRows == 0 || previous == 0 {
		return nil
	}
	cur := float64(current) / float64(currentRows)
	prev := float64(previous) / float64(previousRows)
	v := math.Round((cur-prev)/prev*1000) / 10
	return &v
}
