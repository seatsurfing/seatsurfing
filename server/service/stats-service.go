package service

import (
	"errors"
	"math"
	"sync"
	"time"

	. "github.com/seatsurfing/seatsurfing/server/api"
	. "github.com/seatsurfing/seatsurfing/server/repository"
)

// StatsService computes aggregated booking statistics for the admin dashboard.
type StatsService struct{}

var statsService *StatsService
var statsServiceOnce sync.Once

func GetStatsService() *StatsService {
	statsServiceOnce.Do(func() {
		statsService = &StatsService{}
	})
	return statsService
}

var (
	ErrStatsForbidden = errors.New("not allowed to view stats")
)

// BookingsPerWeekBucketBounds are the (exclusive) upper bounds of the buckets
// users are grouped into by their average number of bookings per week: [0,1),
// [1,2), ..., [4,5). A final open-ended bucket holds everyone at or above the
// last bound.
var BookingsPerWeekBucketBounds = []int{1, 2, 3, 4, 5}

// BookingsPerWeekBucket is the number of users whose average number of bookings
// per week is >= Min and < Max. Max is nil for the open-ended last bucket.
type BookingsPerWeekBucket struct {
	Min   int
	Max   *int
	Users int
}

// GetBookingsPerWeekDistribution groups the users who booked at least once in
// the given window (optionally restricted to a location) by their average
// number of bookings per week. If enter/leave are nil, the window spans from
// the first to the last booking in the result set.
func (s *StatsService) GetBookingsPerWeekDistribution(requestUser *User, organizationID string, location *Location, enter *time.Time, leave *time.Time) ([]BookingsPerWeekBucket, error) {
	if !s.canViewStats(requestUser, organizationID, location) {
		return nil, ErrStatsForbidden
	}
	counts, err := GetBookingRepository().GetCountPerUser(organizationID, location, enter, leave)
	if err != nil {
		return nil, err
	}
	weeks := statsWeeksInWindow(counts, enter, leave)
	res := make([]BookingsPerWeekBucket, len(BookingsPerWeekBucketBounds)+1)
	lower := 0
	for i, upper := range BookingsPerWeekBucketBounds {
		res[i] = BookingsPerWeekBucket{Min: lower, Max: &upper}
		lower = upper
	}
	res[len(res)-1] = BookingsPerWeekBucket{Min: lower}
	for _, c := range counts {
		res[BookingsPerWeekBucketIndex(float64(c.Count)/weeks)].Users++
	}
	return res, nil
}

// BookingDurationBucketBounds are the (exclusive) upper bounds in hours of the
// buckets bookings are grouped into by their duration: [0,4), [4,8), [8,12),
// [12,24). A final open-ended bucket holds all bookings of 24 hours or more.
var BookingDurationBucketBounds = []int{4, 8, 12, 24}

// BookingDurationBucket is the number of bookings whose duration in hours is
// >= Min and < Max. Max is nil for the open-ended last bucket.
type BookingDurationBucket struct {
	Min      int
	Max      *int
	Bookings int
}

// GetBookingDurationDistribution groups the bookings in the given window
// (optionally restricted to a location) by their duration.
func (s *StatsService) GetBookingDurationDistribution(requestUser *User, organizationID string, location *Location, enter *time.Time, leave *time.Time) ([]BookingDurationBucket, error) {
	if !s.canViewStats(requestUser, organizationID, location) {
		return nil, ErrStatsForbidden
	}
	boundsSeconds := make([]int, len(BookingDurationBucketBounds))
	for i, hours := range BookingDurationBucketBounds {
		boundsSeconds[i] = hours * 60 * 60
	}
	counts, err := GetBookingRepository().GetCountByDuration(organizationID, location, enter, leave, boundsSeconds)
	if err != nil {
		return nil, err
	}
	res := make([]BookingDurationBucket, len(counts))
	lower := 0
	for i := range counts {
		res[i] = BookingDurationBucket{Min: lower, Bookings: counts[i]}
		if i < len(BookingDurationBucketBounds) {
			upper := BookingDurationBucketBounds[i]
			res[i].Max = &upper
			lower = upper
		}
	}
	return res, nil
}

func (s *StatsService) canViewStats(requestUser *User, organizationID string, location *Location) bool {
	if !CanAccessOrg(requestUser, organizationID) || !HasPermission(requestUser, organizationID, PermissionAnalytics, PermissionLevelRead) {
		return false
	}
	return location == nil || location.OrganizationID == organizationID
}

// BookingsPerWeekBucketIndex returns the index of the bucket an average number
// of bookings per week falls into.
func BookingsPerWeekBucketIndex(avg float64) int {
	// Round to avoid floating point artefacts such as 1.9999999999 < 2.
	avg = math.Round(avg*1e6) / 1e6
	for i, upper := range BookingsPerWeekBucketBounds {
		if avg < float64(upper) {
			return i
		}
	}
	return len(BookingsPerWeekBucketBounds)
}

// statsWeeksInWindow returns the length of the stats window in weeks (at least one).
func statsWeeksInWindow(counts []*UserBookingCount, enter *time.Time, leave *time.Time) float64 {
	var days float64
	if enter != nil && leave != nil {
		days = math.Round(leave.Sub(*enter).Hours() / 24)
	} else if len(counts) > 0 {
		first, last := counts[0].FirstEnter, counts[0].LastEnter
		for _, c := range counts[1:] {
			if c.FirstEnter.Before(first) {
				first = c.FirstEnter
			}
			if c.LastEnter.After(last) {
				last = c.LastEnter
			}
		}
		firstDay := time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, time.UTC)
		lastDay := time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC)
		days = math.Round(lastDay.Sub(firstDay).Hours()/24) + 1
	}
	return math.Max(days/7, 1)
}
