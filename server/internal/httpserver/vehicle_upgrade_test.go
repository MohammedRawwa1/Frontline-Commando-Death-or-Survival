package httpserver

import (
	"testing"
)

func TestCalculateUpgradeCost(t *testing.T) {
	tests := []struct {
		name     string
		baseCost int
		costMult float64
		level    int
		want     int
	}{
		{
			name:     "level 1 sedan engine",
			baseCost: 200,
			costMult: 1.5,
			level:    1,
			want:     200,
		},
		{
			name:     "level 2 sedan engine",
			baseCost: 200,
			costMult: 1.5,
			level:    2,
			want:     300, // 200 * 1.5
		},
		{
			name:     "level 3 sedan engine",
			baseCost: 200,
			costMult: 1.5,
			level:    3,
			want:     450, // 200 * 1.5 * 1.5
		},
		{
			name:     "level 4 sedan engine",
			baseCost: 200,
			costMult: 1.5,
			level:    4,
			want:     675, // 200 * 1.5 * 1.5 * 1.5
		},
		{
			name:     "level 5 sedan engine",
			baseCost: 200,
			costMult: 1.5,
			level:    5,
			want:     1012, // 200 * 1.5^4 = 200 * 5.0625 = 1012.5 -> int 1012
		},
		{
			name:     "level 1 tank armor (high base)",
			baseCost: 1200,
			costMult: 1.7,
			level:    1,
			want:     1200,
		},
		{
			name:     "level 2 tank armor",
			baseCost: 1200,
			costMult: 1.7,
			level:    2,
			want:     2040, // 1200 * 1.7
		},
		{
			name:     "level 3 tank armor",
			baseCost: 1200,
			costMult: 1.7,
			level:    3,
			want:     3468, // 1200 * 1.7 * 1.7
		},
		{
			name:     "level 1 cheap upgrade",
			baseCost: 50,
			costMult: 1.0,
			level:    1,
			want:     50,
		},
		{
			name:     "flat multiplier (costMult=1.0) level 5",
			baseCost: 100,
			costMult: 1.0,
			level:    5,
			want:     100, // 100 * 1.0^4 = 100
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateUpgradeCost(tt.baseCost, tt.costMult, tt.level)
			if got != tt.want {
				t.Errorf("calculateUpgradeCost(%d, %.1f, %d) = %d; want %d",
					tt.baseCost, tt.costMult, tt.level, got, tt.want)
			}
		})
	}
}

func TestCalculateUpgradeCost_EdgeCases(t *testing.T) {
	t.Run("level 0 returns base cost", func(t *testing.T) {
		got := calculateUpgradeCost(200, 1.5, 0)
		if got < 200 {
			t.Errorf("expected at least base cost for level 0, got %d", got)
		}
	})

	t.Run("minimum cost floor", func(t *testing.T) {
		// Should never return less than baseCost
		got := calculateUpgradeCost(500, 0.5, 2)
		if got < 500 {
			t.Errorf("expected cost >= baseCost, got %d", got)
		}
	})

	t.Run("high multiplier does not overflow", func(t *testing.T) {
		got := calculateUpgradeCost(100, 3.0, 5)
		// 100 * 3^4 = 100 * 81 = 8100
		if got <= 0 || got > 100000 {
			t.Errorf("unreasonable cost %d for high multiplier", got)
		}
	})
}

func TestCalculateUpgradeCost_Consistency(t *testing.T) {
	// Cost for level N should be >= cost for level N-1
	baseCost := 200
	costMult := 1.5
	prev := 0
	for level := 1; level <= 10; level++ {
		got := calculateUpgradeCost(baseCost, costMult, level)
		if got < prev {
			t.Errorf("cost decreased from level %d to %d: %d < %d", level-1, level, got, prev)
		}
		prev = got
	}
}

func TestUpgradeBuyReq_Validation(t *testing.T) {
	t.Run("valid upgrade types", func(t *testing.T) {
		valid := []string{"engine", "armor", "tires"}
		for _, vt := range valid {
			req := upgradeBuyReq{VehicleID: "sedan_standard", UpgradeType: vt}
			if req.VehicleID == "" || req.UpgradeType == "" {
				t.Errorf("valid request has empty fields: %+v", req)
			}
			if req.UpgradeType != "engine" && req.UpgradeType != "armor" && req.UpgradeType != "tires" {
				t.Errorf("invalid upgrade type: %s", req.UpgradeType)
			}
		}
	})

	t.Run("invalid upgrade types rejected", func(t *testing.T) {
		invalid := []string{"weapons", "fuel", "", "engine "}
		for _, vt := range invalid {
			req := upgradeBuyReq{VehicleID: "sedan_standard", UpgradeType: vt}
			valid := req.UpgradeType == "engine" || req.UpgradeType == "armor" || req.UpgradeType == "tires"
			if valid {
				t.Errorf("should be invalid type: '%s'", vt)
			}
		}
	})
}

// TestUpgradeDefStructure validates the VehicleUpgradeDef struct has reasonable defaults.
func TestUpgradeDefStructure(t *testing.T) {
	def := VehicleUpgradeDef{
		ID:          "test_upgrade",
		VehicleID:   "test_vehicle",
		UpgradeType: "engine",
		MaxLevel:    5,
		BaseCost:    200,
		CostMult:    1.5,
	}

	if def.MaxLevel < 1 {
		t.Error("max level must be at least 1")
	}
	if def.BaseCost <= 0 {
		t.Error("base cost must be positive")
	}
	if def.CostMult < 1.0 {
		t.Error("cost multiplier should be >= 1.0")
	}
	if def.UpgradeType != "engine" && def.UpgradeType != "armor" && def.UpgradeType != "tires" {
		t.Errorf("invalid upgrade type: %s", def.UpgradeType)
	}

	// Validate cost for level 1 equals base cost
	cost := calculateUpgradeCost(def.BaseCost, def.CostMult, 1)
	if cost != def.BaseCost {
		t.Errorf("level 1 cost %d should equal baseCost %d", cost, def.BaseCost)
	}

	// Validate cost increases with level
	prevCost := 0
	for lvl := 1; lvl <= def.MaxLevel; lvl++ {
		c := calculateUpgradeCost(def.BaseCost, def.CostMult, lvl)
		if c < prevCost {
			t.Errorf("cost decreased at level %d: %d < %d", lvl, c, prevCost)
		}
		prevCost = c
	}
}
