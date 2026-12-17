package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Delivery is one delivery record supplied by the user.
// Hours are decimal hours of the day (9.5 = 09:30).
// DeliveredHour is nil while a delivery is pending or failed.
type Delivery struct {
	ID            string   `json:"id"`
	Zone          string   `json:"zone"`
	Status        string   `json:"status"` // delivered|pending|failed
	PromisedHour  float64  `json:"promisedHour"`
	DeliveredHour *float64 `json:"deliveredHour"`
	Attempts      int      `json:"attempts"`
}

type TimelineItem struct {
	ID            string   `json:"id"`
	Zone          string   `json:"zone"`
	Status        string   `json:"status"`
	PromisedHour  float64  `json:"promisedHour"`
	DeliveredHour *float64 `json:"deliveredHour"`
	Attempts      int      `json:"attempts"`
	DelayHours    float64  `json:"delayHours"` // max(0, delivered-promised); 0 when not delivered
	OnTime        bool     `json:"onTime"`     // delivered at or before the promised hour
}

type ZoneReport struct {
	Zone          string  `json:"zone"`
	Total         int     `json:"total"`
	Delivered     int     `json:"delivered"`
	Pending       int     `json:"pending"`
	Failed        int     `json:"failed"`
	OnTimePct     float64 `json:"onTimePct"` // % of delivered on time; 0 when none delivered
	AvgDelayHours float64 `json:"avgDelayHours"`
	AvgAttempts   float64 `json:"avgAttempts"`
}

type Report struct {
	Agent         string         `json:"agent"`
	Date          string         `json:"date"`
	Total         int            `json:"total"`
	Delivered     int            `json:"delivered"`
	Pending       int            `json:"pending"`
	Failed        int            `json:"failed"`
	OnTime        int            `json:"onTime"`
	Late          int            `json:"late"`
	OnTimePct     float64        `json:"onTimePct"`
	AvgDelayHours float64        `json:"avgDelayHours"`
	AvgAttempts   float64        `json:"avgAttempts"`
	Zones         []ZoneReport   `json:"zones"`
	Timeline      []TimelineItem `json:"timeline"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func validHour(h float64) bool { return h >= 0 && h <= 24 && !math.IsNaN(h) && !math.IsInf(h, 0) }

// BuildReport organizes delivery records into process indicators:
// totals by status, on-time percentage, average delay (early counts as 0),
// average attempts, per-zone indicators and a timeline ordered by promised hour.
func BuildReport(deliveries []Delivery) (Report, error) {
	if len(deliveries) == 0 {
		return Report{}, fmt.Errorf("no deliveries")
	}
	r := Report{Agent: "ara1220", Date: "2026-12-17", Total: len(deliveries),
		Zones: []ZoneReport{}, Timeline: []TimelineItem{}}
	type zoneAgg struct {
		z          ZoneReport
		onTime     int
		delaySum   float64
		attemptSum int
	}
	zones := map[string]*zoneAgg{}
	var delaySum float64
	var attemptSum int
	seen := map[string]bool{}
	for _, d := range deliveries {
		d.ID = strings.TrimSpace(d.ID)
		d.Zone = strings.TrimSpace(d.Zone)
		d.Status = strings.ToLower(strings.TrimSpace(d.Status))
		if d.ID == "" {
			return Report{}, fmt.Errorf("delivery without id")
		}
		if seen[d.ID] {
			return Report{}, fmt.Errorf("duplicate delivery id %s", d.ID)
		}
		seen[d.ID] = true
		if d.Zone == "" {
			return Report{}, fmt.Errorf("delivery %s without zone", d.ID)
		}
		if d.Status != "delivered" && d.Status != "pending" && d.Status != "failed" {
			return Report{}, fmt.Errorf("delivery %s: status must be delivered, pending or failed", d.ID)
		}
		if !validHour(d.PromisedHour) {
			return Report{}, fmt.Errorf("delivery %s: promisedHour must be between 0 and 24", d.ID)
		}
		if d.DeliveredHour != nil && !validHour(*d.DeliveredHour) {
			return Report{}, fmt.Errorf("delivery %s: deliveredHour must be between 0 and 24", d.ID)
		}
		if d.Status == "delivered" && d.DeliveredHour == nil {
			return Report{}, fmt.Errorf("delivery %s: delivered status requires deliveredHour", d.ID)
		}
		if d.Attempts < 0 {
			return Report{}, fmt.Errorf("delivery %s: attempts cannot be negative", d.ID)
		}
		item := TimelineItem{ID: d.ID, Zone: d.Zone, Status: d.Status,
			PromisedHour: d.PromisedHour, DeliveredHour: d.DeliveredHour, Attempts: d.Attempts}
		za, ok := zones[d.Zone]
		if !ok {
			za = &zoneAgg{z: ZoneReport{Zone: d.Zone}}
			zones[d.Zone] = za
		}
		za.z.Total++
		za.attemptSum += d.Attempts
		attemptSum += d.Attempts
		switch d.Status {
		case "delivered":
			r.Delivered++
			za.z.Delivered++
			delay := *d.DeliveredHour - d.PromisedHour
			if delay <= 0 {
				item.OnTime = true
				r.OnTime++
				za.onTime++
			} else {
				item.DelayHours = round2(delay)
				r.Late++
			}
			delaySum += item.DelayHours
			za.delaySum += item.DelayHours
		case "pending":
			r.Pending++
			za.z.Pending++
		case "failed":
			r.Failed++
			za.z.Failed++
		}
		r.Timeline = append(r.Timeline, item)
	}
	if r.Delivered > 0 {
		r.OnTimePct = round2(float64(r.OnTime) / float64(r.Delivered) * 100)
		r.AvgDelayHours = round2(delaySum / float64(r.Delivered))
	}
	r.AvgAttempts = round2(float64(attemptSum) / float64(r.Total))
	names := make([]string, 0, len(zones))
	for name := range zones {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		za := zones[name]
		if za.z.Delivered > 0 {
			za.z.OnTimePct = round2(float64(za.onTime) / float64(za.z.Delivered) * 100)
			za.z.AvgDelayHours = round2(za.delaySum / float64(za.z.Delivered))
		}
		za.z.AvgAttempts = round2(float64(za.attemptSum) / float64(za.z.Total))
		r.Zones = append(r.Zones, za.z)
	}
	sort.SliceStable(r.Timeline, func(i, j int) bool {
		if r.Timeline[i].PromisedHour != r.Timeline[j].PromisedHour {
			return r.Timeline[i].PromisedHour < r.Timeline[j].PromisedHour
		}
		return r.Timeline[i].ID < r.Timeline[j].ID
	})
	return r, nil
}

func hour(v float64) *float64 { return &v }

// DemoDeliveries is fixed fictional data (reference date 2026-12-17), fully offline.
func DemoDeliveries() []Delivery {
	return []Delivery{
		{"D-101", "North", "delivered", 9, hour(8.5), 1},
		{"D-102", "Center", "delivered", 9.5, hour(10.25), 2},
		{"D-103", "South", "delivered", 10, hour(10), 1},
		{"D-104", "East", "pending", 11, nil, 1},
		{"D-105", "West", "delivered", 11.5, hour(12.5), 3},
		{"D-106", "North", "failed", 12, nil, 3},
		{"D-107", "South", "delivered", 13, hour(12.75), 1},
		{"D-108", "East", "delivered", 14, hour(14.5), 2},
		{"D-109", "Center", "pending", 15, nil, 1},
		{"D-110", "West", "delivered", 16, hour(15.5), 1},
	}
}
