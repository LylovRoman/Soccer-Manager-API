package services

import (
	"math/rand"
	"soccer-manager/internal/db"
	"time"
)

type TeamGenerator struct {
	names     []string
	lastNames []string
	countries []string
}

func NewTeamGenerator() *TeamGenerator {
	return &TeamGenerator{
		names:     []string{"John", "Michael", "David", "Chris", "Alex", "Tom", "Oliver", "James", "William", "Lucas"},
		lastNames: []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Martinez", "Silva"},
		countries: []string{"USA", "England", "Spain", "Germany", "France", "Brazil", "Argentina", "Italy", "Portugal", "Netherlands"},
	}
}

func (g *TeamGenerator) GeneratePlayers(teamID int64) []db.CreatePlayersBatchParams {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	var players []db.CreatePlayersBatchParams

	positions := []struct {
		pos   db.PositionEnum
		count int
	}{
		{db.PositionEnumGK, 3},
		{db.PositionEnumDEF, 6},
		{db.PositionEnumMID, 6},
		{db.PositionEnumATT, 5},
	}

	for _, p := range positions {
		for i := 0; i < p.count; i++ {
			players = append(players, db.CreatePlayersBatchParams{
				TeamID:      teamID,
				FirstName:   g.names[r.Intn(len(g.names))],
				LastName:    g.lastNames[r.Intn(len(g.lastNames))],
				Country:     g.countries[r.Intn(len(g.countries))],
				Age:         int32(r.Intn(23) + 18), // 18 to 40
				Position:    p.pos,
				MarketValue: 1000000,
			})
		}
	}

	return players
}
