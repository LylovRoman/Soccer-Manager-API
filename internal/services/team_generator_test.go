package services_test

import (
	"soccer-manager/internal/db"
	"soccer-manager/internal/services"
	"testing"
)

func TestTeamGenerator_GeneratePlayers(t *testing.T) {
	generator := services.NewTeamGenerator()
	
	// Assuming teamID is 1
	players := generator.GeneratePlayers(1)

	if len(players) != 20 {
		t.Errorf("Expected 20 players, got %d", len(players))
	}

	counts := map[db.PositionEnum]int{
		db.PositionEnumGK:  0,
		db.PositionEnumDEF: 0,
		db.PositionEnumMID: 0,
		db.PositionEnumATT: 0,
	}

	for _, p := range players {
		if p.TeamID != 1 {
			t.Errorf("Expected player team ID to be 1, got %d", p.TeamID)
		}
		if p.Age < 18 || p.Age > 40 {
			t.Errorf("Expected player age to be between 18 and 40, got %d", p.Age)
		}
		if p.MarketValue != 1000000 {
			t.Errorf("Expected player market value to be 1000000, got %d", p.MarketValue)
		}
		if p.FirstName == "" || p.LastName == "" || p.Country == "" {
			t.Errorf("Expected player to have first name, last name and country")
		}
		counts[p.Position]++
	}

	if counts[db.PositionEnumGK] != 3 {
		t.Errorf("Expected 3 Goalkeepers, got %d", counts[db.PositionEnumGK])
	}
	if counts[db.PositionEnumDEF] != 6 {
		t.Errorf("Expected 6 Defenders, got %d", counts[db.PositionEnumDEF])
	}
	if counts[db.PositionEnumMID] != 6 {
		t.Errorf("Expected 6 Midfielders, got %d", counts[db.PositionEnumMID])
	}
	if counts[db.PositionEnumATT] != 5 {
		t.Errorf("Expected 5 Attackers, got %d", counts[db.PositionEnumATT])
	}
}
