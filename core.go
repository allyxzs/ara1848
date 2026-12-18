package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

const chartTitle = "Fare value score"

type Option struct {
	Name       string  `json:"name"`
	Base       float64 `json:"base"`
	PerKm      float64 `json:"perKm"`
	PerMin     float64 `json:"perMin"`
	BookingFee float64 `json:"bookingFee"`
	Surge      float64 `json:"surge"`
	DistanceKm float64 `json:"distanceKm"`
	Minutes    float64 `json:"minutes"`
}
type input struct {
	Options []Option `json:"options"`
}

func Analyze(opts []Option) (Report, error) {
	if len(opts) == 0 {
		return Report{}, fmt.Errorf("at least one option is required")
	}
	items := make([]Item, 0, len(opts))
	for _, o := range opts {
		if strings.TrimSpace(o.Name) == "" {
			return Report{}, fmt.Errorf("option name is required")
		}
		if o.DistanceKm <= 0 || o.Minutes <= 0 {
			return Report{}, fmt.Errorf("%s: distanceKm and minutes must be > 0", o.Name)
		}
		if o.Base < 0 || o.PerKm < 0 || o.PerMin < 0 || o.BookingFee < 0 {
			return Report{}, fmt.Errorf("%s: tariff values must be >= 0", o.Name)
		}
		if o.Surge < 0.5 || o.Surge > 6 {
			return Report{}, fmt.Errorf("%s: surge must be between 0.5 and 6", o.Name)
		}
		distPart := o.PerKm * o.DistanceKm
		timePart := o.PerMin * o.Minutes
		fare := (o.Base+distPart+timePart)*o.Surge + o.BookingFee
		low, high := fare*0.92, fare*1.12 // traffic / route range, not false precision
		score := 112 - fare*1.5 - math.Max(0, o.Surge-1)*16
		notes := []string{}
		if o.Surge >= 1.8 {
			notes = append(notes, "heavy surge: waiting 15-20 min or walking to a calmer street often halves this")
		} else if o.Surge > 1.15 {
			notes = append(notes, "surge is active — the same ride may cost less shortly")
		}
		if o.BookingFee > fare*0.18 {
			notes = append(notes, "booking fee is a large share of this fare (short-trip effect)")
		}
		if timePart > distPart && o.Minutes > 25 {
			notes = append(notes, "time charges beat distance charges here — traffic is what you pay for")
		}
		items = append(items, Item{
			Name: o.Name, Tag: fmt.Sprintf("surge ×%.2f", o.Surge), Score: score,
			Main:   fmt.Sprintf("€%.2f (range €%.2f–€%.2f)", round2(fare), round2(low), round2(high)),
			Detail: fmt.Sprintf("base €%.2f + %.1f km €%.2f + %.0f min €%.2f, ×%.2f + fee €%.2f · €%.2f/km", o.Base, o.DistanceKm, distPart, o.Minutes, timePart, o.Surge, o.BookingFee, fare/o.DistanceKm),
			Notes:  notes,
		})
	}
	return finish(items, "%d fare options estimated · best value: %s"), nil
}

func ParseInput(raw []byte) (Report, error) {
	var in input
	if err := json.Unmarshal(raw, &in); err != nil {
		return Report{}, fmt.Errorf("invalid JSON: %w", err)
	}
	return Analyze(in.Options)
}

func DemoReport() (Report, error) {
	return Analyze([]Option{
		{Name: "City Taxi (metered)", Base: 3.50, PerKm: 1.10, PerMin: 0.25, BookingFee: 0, Surge: 1.0, DistanceKm: 8.4, Minutes: 22},
		{Name: "RideApp Standard", Base: 1.80, PerKm: 0.95, PerMin: 0.18, BookingFee: 1.20, Surge: 1.4, DistanceKm: 8.4, Minutes: 22},
		{Name: "RideApp Calm Hour", Base: 1.80, PerKm: 0.95, PerMin: 0.18, BookingFee: 1.20, Surge: 1.0, DistanceKm: 8.4, Minutes: 22},
		{Name: "Premium Sedan", Base: 6.00, PerKm: 1.90, PerMin: 0.40, BookingFee: 2.00, Surge: 1.2, DistanceKm: 8.4, Minutes: 22},
		{Name: "Airport Fixed Fare", Base: 28.00, PerKm: 0, PerMin: 0, BookingFee: 0, Surge: 1.0, DistanceKm: 8.4, Minutes: 22},
	})
}
