// Package condoreserve works out how much a condo association needs to put
// into reserves each year, and what that means per unit per month.
//
// It uses the straight-line method, one building component at a time. The
// replacement cost, optionally grown by inflation over the remaining life,
// less the reserve already set aside for the component, is divided by the
// years left. The yearly amounts are added up, divided by 12 and divided by
// the number of units.
//
// The same calculation runs in the browser on the
// [Florida condo reserve calculator] page. The costs and remaining lives
// should come from a structural integrity reserve study; the [SIRS guide]
// explains what that study covers.
//
// The package does not model pooled reserves, interest on the reserve balance
// or unequal shares per unit. It is general information, not legal,
// engineering or financial advice.
//
// [Florida condo reserve calculator]: https://agenbord.co/florida-condo-reserve-calculator
// [SIRS guide]: https://agenbord.co/guides/florida-sirs-structural-integrity-reserve-study
package condoreserve

import "math"

// Component is one part of the building that has to be repaired or replaced.
type Component struct {
	Name string
	// Cost is the estimated replacement or deferred-maintenance cost today, in dollars.
	Cost float64
	// RemainingLife is the number of years until the work is due.
	RemainingLife float64
	// Balance is the reserve already set aside for this component, in dollars.
	Balance float64
}

// Line is the result for one component.
type Line struct {
	Name          string
	Cost          float64
	RemainingLife int
	Balance       float64
	// FutureCost is Cost grown by inflation over the remaining life.
	FutureCost float64
	// Shortfall is what is still to be saved. It is never below zero.
	Shortfall float64
	// Annual is the yearly contribution for this component.
	Annual float64
	// FundedPct compares Balance with today's Cost, from 0 to 100.
	FundedPct float64
}

// Result is the reserve need of the whole association. Amounts are unrounded dollars.
type Result struct {
	Lines        []Line
	TotalCost    float64
	TotalBalance float64
	TotalAnnual  float64
	MonthlyTotal float64
	// MonthlyPerUnit is an equal share. Real assessments follow each unit's
	// share in the declaration of condominium.
	MonthlyPerUnit float64
	FundedPct      float64
}

// Compute returns the yearly and monthly reserve need for the components.
// inflationPct is the yearly cost inflation in percent; use 0 for none.
//
// Input is cleaned rather than rejected: negative, infinite or missing amounts
// count as 0, and the remaining life and the number of units are rounded to
// whole numbers of at least 1.
func Compute(components []Component, units float64, inflationPct float64) Result {
	rate := clean(inflationPct, 0) / 100
	r := Result{Lines: make([]Line, 0, len(components))}
	for _, c := range components {
		l := Line{
			Name:          c.Name,
			Cost:          clean(c.Cost, 0),
			Balance:       clean(c.Balance, 0),
			RemainingLife: whole(c.RemainingLife),
		}
		life := float64(l.RemainingLife)
		l.FutureCost = l.Cost * math.Pow(1+rate, life)
		l.Shortfall = math.Max(0, l.FutureCost-l.Balance)
		l.Annual = l.Shortfall / life
		l.FundedPct = funded(l.Balance, l.Cost)
		r.TotalCost += l.Cost
		r.TotalBalance += l.Balance
		r.TotalAnnual += l.Annual
		r.Lines = append(r.Lines, l)
	}
	r.MonthlyTotal = r.TotalAnnual / 12
	r.MonthlyPerUnit = r.MonthlyTotal / float64(whole(units))
	r.FundedPct = funded(r.TotalBalance, r.TotalCost)
	return r
}

func clean(n, min float64) float64 {
	if math.IsNaN(n) || math.IsInf(n, 0) || n < min {
		return min
	}
	return n
}

func whole(n float64) int {
	return int(math.Max(1, math.Floor(clean(n, 1)+0.5)))
}

func funded(balance, cost float64) float64 {
	if cost <= 0 {
		return 100
	}
	return math.Min(100, balance/cost*100)
}
