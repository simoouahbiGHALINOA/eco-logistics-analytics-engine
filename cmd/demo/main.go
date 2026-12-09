package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-logistics-analytics-engine/internal/analyticsengine"
)

func main() {
	metrics, err := analyticsengine.Analyze([]analyticsengine.Shipment{
		{ID: "shipment-001", CapacityUnits: 1200, LoadUnits: 900, CostCents: 48500, OnTime: true},
		{ID: "shipment-002", CapacityUnits: 800, LoadUnits: 600, CostCents: 37250, OnTime: false},
		{ID: "shipment-003", CapacityUnits: 1000, LoadUnits: 950, CostCents: 42100, OnTime: true},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Shipments: %d | capacity utilization: %.1f%% | average cost: %.0f cents | on-time: %.1f%%\n",
		metrics.ShipmentCount, metrics.CapacityUtilization*100, metrics.AverageCostCents, metrics.OnTimeRate*100)
}
