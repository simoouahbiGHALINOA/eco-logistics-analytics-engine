package analyticsengine

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestAnalyzeComputesCapacityCostAndOnTimeMetrics(t *testing.T) {
	shipments := []Shipment{
		{ID: "S-2", CapacityUnits: 200, LoadUnits: 100, CostCents: 5000, OnTime: false},
		{ID: "S-1", CapacityUnits: 100, LoadUnits: 90, CostCents: 3000, OnTime: true},
	}
	got, err := Analyze(shipments)
	if err != nil {
		t.Fatal(err)
	}
	want := Metrics{
		ShipmentCount: 2, OnTimeCount: 1, LateCount: 1,
		TotalCapacityUnits: 300, TotalLoadUnits: 190, UnusedCapacityUnits: 110,
		CapacityUtilization: 190.0 / 300, TotalCostCents: 8000,
		AverageCostCents: 4000, OnTimeRate: 0.5,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Analyze() = %#v, want %#v", got, want)
	}
}

func TestAnalyzeIsIndependentOfInputOrder(t *testing.T) {
	first := []Shipment{{ID: "b", CapacityUnits: 5, LoadUnits: 2, CostCents: 20, OnTime: true}, {ID: "a", CapacityUnits: 7, LoadUnits: 3, CostCents: 30}}
	second := []Shipment{first[1], first[0]}
	got1, err := Analyze(first)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := Analyze(second)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got1, got2) {
		t.Fatalf("metrics vary with input order: %#v != %#v", got1, got2)
	}
}

func TestAnalyzeRejectsInvalidDuplicateAndOverflow(t *testing.T) {
	tests := []struct {
		name      string
		shipments []Shipment
		want      error
	}{
		{"load exceeds capacity", []Shipment{{ID: "x", CapacityUnits: 2, LoadUnits: 3}}, ErrInvalidShipment},
		{"duplicate id", []Shipment{{ID: "x", CapacityUnits: 1}, {ID: "x", CapacityUnits: 1}}, ErrDuplicateShipment},
		{"capacity overflow", []Shipment{{ID: "x", CapacityUnits: math.MaxInt64}, {ID: "y", CapacityUnits: 1}}, ErrMetricOverflow},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Analyze(test.shipments); !errors.Is(err, test.want) {
				t.Fatalf("Analyze() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestAnalyzeEmptyInputReturnsZeroMetrics(t *testing.T) {
	got, err := Analyze(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != (Metrics{}) {
		t.Fatalf("Analyze(nil) = %#v, want zero metrics", got)
	}
}
