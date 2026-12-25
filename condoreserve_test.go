package condoreserve

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

type testCase struct {
	Name         string  `json:"name"`
	Units        float64 `json:"units"`
	InflationPct float64 `json:"inflationPct"`
	Components   []struct {
		Name          string  `json:"name"`
		Cost          float64 `json:"cost"`
		RemainingLife float64 `json:"remainingLife"`
		Balance       float64 `json:"balance"`
	} `json:"components"`
	Expect struct {
		TotalAnnual    float64 `json:"totalAnnual"`
		MonthlyTotal   float64 `json:"monthlyTotal"`
		MonthlyPerUnit float64 `json:"monthlyPerUnit"`
		FundedPct      float64 `json:"fundedPct"`
	} `json:"expect"`
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.005 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// The cases in testdata are shared with the JavaScript and Python versions.
func TestSharedCases(t *testing.T) {
	raw, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []testCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var in []Component
			for _, x := range c.Components {
				in = append(in, Component{Name: x.Name, Cost: x.Cost, RemainingLife: x.RemainingLife, Balance: x.Balance})
			}
			r := Compute(in, c.Units, c.InflationPct)
			near(t, "TotalAnnual", r.TotalAnnual, c.Expect.TotalAnnual)
			near(t, "MonthlyTotal", r.MonthlyTotal, c.Expect.MonthlyTotal)
			near(t, "MonthlyPerUnit", r.MonthlyPerUnit, c.Expect.MonthlyPerUnit)
			near(t, "FundedPct", r.FundedPct, c.Expect.FundedPct)
		})
	}
}

func TestInvalidNumbersCountAsZero(t *testing.T) {
	r := Compute([]Component{{Name: "Roof", Cost: math.NaN(), RemainingLife: math.Inf(1), Balance: -5}}, math.NaN(), -3)
	if r.TotalAnnual != 0 || r.Lines[0].RemainingLife != 1 || r.Lines[0].Balance != 0 {
		t.Errorf("unexpected result: %+v", r)
	}
}

func ExampleCompute() {
	r := Compute([]Component{
		{Name: "Roof", Cost: 450000, RemainingLife: 8, Balance: 120000},
		{Name: "Plumbing", Cost: 350000, RemainingLife: 15, Balance: 40000},
		{Name: "Windows and exterior doors", Cost: 520000, RemainingLife: 14, Balance: 50000},
	}, 60, 0)
	fmt.Printf("per year: $%.2f\n", r.TotalAnnual)
	fmt.Printf("per unit per month: $%.2f\n", r.MonthlyPerUnit)
	// Output:
	// per year: $95488.10
	// per unit per month: $132.62
}
