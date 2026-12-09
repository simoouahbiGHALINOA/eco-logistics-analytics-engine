package analyticsengine

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrInvalidShipment   = errors.New("invalid shipment")
	ErrDuplicateShipment = errors.New("duplicate shipment id")
	ErrMetricOverflow    = errors.New("metric total overflows int64")
)

type Shipment struct {
	ID            string
	CapacityUnits int64
	LoadUnits     int64
	CostCents     int64
	OnTime        bool
}

type Metrics struct {
	ShipmentCount       int
	OnTimeCount         int
	LateCount           int
	TotalCapacityUnits  int64
	TotalLoadUnits      int64
	UnusedCapacityUnits int64
	CapacityUtilization float64
	TotalCostCents      int64
	AverageCostCents    float64
	OnTimeRate          float64
}

// Analyze returns reproducible fleet-level capacity, cost, and delivery metrics.
func Analyze(shipments []Shipment) (Metrics, error) {
	var metrics Metrics
	seen := make(map[string]struct{}, len(shipments))

	for _, shipment := range shipments {
		if shipment.ID == "" || shipment.CapacityUnits <= 0 || shipment.LoadUnits < 0 || shipment.LoadUnits > shipment.CapacityUnits || shipment.CostCents < 0 {
			return Metrics{}, fmt.Errorf("%w: shipment %q has invalid id, capacity, load, or cost", ErrInvalidShipment, shipment.ID)
		}
		if _, exists := seen[shipment.ID]; exists {
			return Metrics{}, fmt.Errorf("%w: %q", ErrDuplicateShipment, shipment.ID)
		}
		seen[shipment.ID] = struct{}{}

		var err error
		if metrics.TotalCapacityUnits, err = add(metrics.TotalCapacityUnits, shipment.CapacityUnits); err != nil {
			return Metrics{}, err
		}
		if metrics.TotalLoadUnits, err = add(metrics.TotalLoadUnits, shipment.LoadUnits); err != nil {
			return Metrics{}, err
		}
		if metrics.TotalCostCents, err = add(metrics.TotalCostCents, shipment.CostCents); err != nil {
			return Metrics{}, err
		}
		if shipment.OnTime {
			metrics.OnTimeCount++
		} else {
			metrics.LateCount++
		}
	}

	metrics.ShipmentCount = len(shipments)
	metrics.UnusedCapacityUnits = metrics.TotalCapacityUnits - metrics.TotalLoadUnits
	if metrics.TotalCapacityUnits > 0 {
		metrics.CapacityUtilization = float64(metrics.TotalLoadUnits) / float64(metrics.TotalCapacityUnits)
	}
	if metrics.ShipmentCount > 0 {
		metrics.AverageCostCents = float64(metrics.TotalCostCents) / float64(metrics.ShipmentCount)
		metrics.OnTimeRate = float64(metrics.OnTimeCount) / float64(metrics.ShipmentCount)
	}
	return metrics, nil
}

func add(total, value int64) (int64, error) {
	if value > math.MaxInt64-total {
		return 0, ErrMetricOverflow
	}
	return total + value, nil
}
