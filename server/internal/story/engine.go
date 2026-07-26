package story

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"frontline/server/internal/game"
)

// TimeoutGraceMS absorbs network latency on top of the scaled node timer.
const TimeoutGraceMS = 2000

var (
	ErrEnded             = errors.New("campaign ended")
	ErrChoiceUnavailable = errors.New("choice unavailable")
	ErrBadDifficulty     = errors.New("invalid difficulty")

	// lineageMgr is wired at server startup for generational legacy tracking.
	// When a campaign ends in death, the soldier's legacy is recorded for future generations.
	lineageMgr *game.LineageManager
	lineageMu  sync.RWMutex
)

// SetLineageManager wires the generational legacy system into the story engine.
// Called from server startup (main.go -> New()).
func SetLineageManager(lm *game.LineageManager) {
	lineageMu.Lock()
	defer lineageMu.Unlock()
	lineageMgr = lm
}

type State struct {
	NodeID     string
	Reputation int
	Alive      []string
	Intel      []string
	Difficulty string
	Ended      bool
	Ending     string
	UpdatedAt  time.Time
}

type Outcome struct {
	State     State
	Events    []string
	XPAwarded int
	TimedOut  bool

	// Encounter fields: non-empty when the next node has a combat encounter.
	EncounterPreset string // preset name for the encounter (e.g., "heavily_guarded")
	PhaseDialogue   map[string]string // phase→dialogue for the encounter
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

func LoadOrStart(ctx context.Context, pool *pgxpool.Pool, playerID int64) (State, error) {
	var s State
	var squad, intel string
	err := pool.QueryRow(ctx,
		`SELECT node_id, reputation, squad_alive, intel, difficulty, ended, ending, updated_at
		 FROM story_states WHERE player_id = $1`, playerID,
	).Scan(&s.NodeID, &s.Reputation, &squad, &intel, &s.Difficulty, &s.Ended, &s.Ending, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		s = State{
			NodeID:     StartNodeID,
			Alive:      append([]string{}, DefaultSquad...),
			Difficulty: "regular",
			UpdatedAt:  time.Now(),
		}
		_, err = pool.Exec(ctx,
			`INSERT INTO story_states (player_id, node_id, squad_alive) VALUES ($1, $2, $3)`,
			playerID, s.NodeID, strings.Join(s.Alive, ","))
		return s, err
	}
	if err != nil {
		return State{}, err
	}
	s.Alive = splitCSV(squad)
	s.Intel = splitCSV(intel)
	return s, nil
}

func Restart(ctx context.Context, pool *pgxpool.Pool, playerID int64, difficulty string) (State, error) {
	if difficulty == "" {
		difficulty = "regular"
	}
	if _, ok := Difficulties[difficulty]; !ok {
		return State{}, ErrBadDifficulty
	}
	_, err := pool.Exec(ctx, `
		INSERT INTO story_states (player_id, node_id, squad_alive, difficulty)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (player_id) DO UPDATE SET
			node_id = EXCLUDED.node_id,
			reputation = 0,
			squad_alive = EXCLUDED.squad_alive,
			intel = '',
			difficulty = EXCLUDED.difficulty,
			ended = FALSE,
			ending = '',
			updated_at = now()`,
		playerID, StartNodeID, strings.Join(DefaultSquad, ","), difficulty)
	if err != nil {
		return State{}, err
	}
	return LoadOrStart(ctx, pool, playerID)
}

// ScaledTimerMS returns the node timer adjusted for campaign difficulty.
func ScaledTimerMS(node Node, difficulty string) int {
	diff, ok := Difficulties[difficulty]
	if !ok {
		diff = Difficulties["regular"]
	}
	return node.TimedMS * diff.TimerPct / 100
}

// Advance applies a choice server-side. Timed nodes are enforced with the
// server clock (updated_at of the previous transition), so a tampered
// client cannot buy itself more time. A client may voluntarily submit
// "timeout" when its local countdown expires.
func Advance(ctx context.Context, pool *pgxpool.Pool, playerID int64, playerLevel int, choiceID string) (Outcome, error) {
	s, err := LoadOrStart(ctx, pool, playerID)
	if err != nil {
		return Outcome{}, err
	}
	if s.Ended {
		return Outcome{}, ErrEnded
	}
	node, ok := Nodes[s.NodeID]
	if !ok {
		return Outcome{}, ErrChoiceUnavailable
	}

	diff, ok := Difficulties[s.Difficulty]
	if !ok {
		diff = Difficulties["regular"]
	}

	out := Outcome{}
	prevNode := s.NodeID
	var next string

	scaledMS := ScaledTimerMS(node, s.Difficulty)
	elapsed := time.Since(s.UpdatedAt)
	timedOut := node.TimedMS > 0 &&
		(choiceID == "timeout" || elapsed > time.Duration(scaledMS+TimeoutGraceMS)*time.Millisecond)

	if timedOut {
		out.TimedOut = true
		out.Events = append(out.Events, "HESITATION COSTS LIVES")
		for _, name := range splitCSV(node.TimeoutKills) {
			kill(&s, name, &out)
		}
		next = node.TimeoutNext
	} else {
		var chosen *Choice
		for i := range node.Choices {
			if node.Choices[i].ID == choiceID {
				chosen = &node.Choices[i]
				break
			}
		}
		if chosen == nil || playerLevel < chosen.MinLevel || len(s.Alive) < chosen.RequiresAliveCount {
			return Outcome{}, ErrChoiceUnavailable
		}
		// Check node-level MinLevelOverride (applies to all choices on this node)
		if node.MinLevelOverride > 0 && playerLevel < node.MinLevelOverride {
			return Outcome{}, ErrChoiceUnavailable
		}

		if chosen.IntelID != "" {
			for _, got := range s.Intel {
				if got == chosen.IntelID {
					return Outcome{}, ErrChoiceUnavailable
				}
			}
			s.Intel = append(s.Intel, chosen.IntelID)
			out.Events = append(out.Events, fmt.Sprintf("INTEL SECURED %d/%d", len(s.Intel), TotalIntel))
			next = s.NodeID // intel pickups do not advance the mission
		} else {
			s.Reputation += chosen.Reputation
			for _, name := range splitCSV(chosen.Kills) {
				kill(&s, name, &out)
			}
			next = chosen.Next
		}

		if chosen.XP > 0 {
			out.XPAwarded = chosen.XP * diff.XPPct / 100
			if out.XPAwarded > 500 {
				out.XPAwarded = 500
			}
		}
	}

	nextNode := Nodes[next]
	s.NodeID = next
	if nextNode.Ending != "" {
		s.Ended = true
		s.Ending = nextNode.Ending

		// ── Generational Lineage Recording ────────────────────────
		// When a campaign ends in death, record the soldier's legacy
		// so the next generation inherits their deeds.
		if s.Ending == "death" {
			lineageMu.RLock()
			lm := lineageMgr
			lineageMu.RUnlock()

			if lm != nil {
				// Determine era from the node's act name
				era := determineEraFromNode(nextNode.Act)

				// Load existing lineage to get the correct generation number for naming
				lineage, loadErr := lm.LoadOrCreateLineage(ctx, playerID, "")
				nextGen := 1
				if loadErr == nil && lineage != nil {
					nextGen = len(lineage.Generations) + 1
				}

				soldierName, rank := game.GenerateSoldierName(era, nextGen)

				// Count intel collected
				intelCount := 0
				for _, i := range s.Intel {
					if i != "" {
						intelCount++
					}
				}

				entry := game.LineageEntry{
					Era:          era,
					SoldierName:  soldierName,
					Rank:         rank,
					FinalRep:     s.Reputation,
					IntelFound:   intelCount,
					EnemiesKilled: 0, // would be tracked from session stats
					Ending:       "death",
					DiedAtNode:   next,
					DiedAtTime:   time.Now(),
				}

				_, _ = lm.RecordDeath(ctx, playerID, entry)
			}
		}
	}

	// Apply generational XP boost if lineage exists
	lineageMu.RLock()
	lm := lineageMgr
	lineageMu.RUnlock()
	if lm != nil && out.XPAwarded > 0 {
		// Legacy XP boost from ancestral deeds
		out.XPAwarded = int(float64(out.XPAwarded) * 1.1) // simplified boost
		if out.XPAwarded > 750 {
			out.XPAwarded = 750
		}
	}

	// If the next node has an encounter, populate the encounter metadata
	if nextNode.EncounterPreset != "" {
		out.EncounterPreset = nextNode.EncounterPreset
		out.PhaseDialogue = nextNode.PhaseDialogue
	}

	if _, err := pool.Exec(ctx, `
		UPDATE story_states SET node_id = $2, reputation = $3, squad_alive = $4,
			intel = $5, ended = $6, ending = $7, updated_at = now()
		WHERE player_id = $1`,
		playerID, s.NodeID, s.Reputation, strings.Join(s.Alive, ","),
		strings.Join(s.Intel, ","), s.Ended, s.Ending,
	); err != nil {
		return Outcome{}, err
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO story_log (player_id, node_id, choice_id, timed_out)
		VALUES ($1, $2, $3, $4)`,
		playerID, prevNode, choiceID, out.TimedOut,
	); err != nil {
		return Outcome{}, err
	}

	s.UpdatedAt = time.Now()
	out.State = s
	return out, nil
}

// determineEraFromNode maps a node's act string to a generational era.
func determineEraFromNode(act string) game.Era {
	actLower := strings.ToLower(act)
	switch {
	case strings.Contains(actLower, "napoleon"):
		return game.EraNapoleonic
	case strings.Contains(actLower, "civil") || strings.Contains(actLower, "brother"):
		return game.EraCivilWar
	case strings.Contains(actLower, "world war i") || strings.Contains(actLower, "great war") || strings.Contains(actLower, "machine gun"):
		return game.EraWWI
	case strings.Contains(actLower, "world war ii") || strings.Contains(actLower, "nazi"):
		return game.EraWWII
	case strings.Contains(actLower, "cold war") || strings.Contains(actLower, "nuclear") || strings.Contains(actLower, "korea"):
		return game.EraColdWar
	case strings.Contains(actLower, "desert storm") || strings.Contains(actLower, "general"):
		return game.EraModern
	case strings.Contains(actLower, "terror") || strings.Contains(actLower, "forever war"):
		return game.EraWarOnTerror
	case strings.Contains(actLower, "israel") || strings.Contains(actLower, "promised"):
		return game.EraIsrael
	case strings.Contains(actLower, "drone") || strings.Contains(actLower, "ukraine"):
		return game.EraDrone
	case strings.Contains(actLower, "final stand") || strings.Contains(actLower, "first light"):
		return game.EraFuture
	default:
		return game.EraNapoleonic
	}
}

func kill(s *State, name string, out *Outcome) {
	for i, member := range s.Alive {
		if member == name {
			s.Alive = append(s.Alive[:i], s.Alive[i+1:]...)
			out.Events = append(out.Events, strings.ToUpper(name)+": LOST")
			return
		}
	}
	// The named operative is already gone; fate takes whoever is closest.
	if len(s.Alive) > 0 {
		fallen := s.Alive[0]
		s.Alive = s.Alive[1:]
		out.Events = append(out.Events, strings.ToUpper(fallen)+": LOST")
	}
}
