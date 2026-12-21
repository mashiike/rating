package ratingutil

import (
	"errors"
	"time"

	"github.com/mashiike/rating"
)

// Service is usecase
type Service struct {
	*Config
}

// New creates a service class for this package.
func New(config *Config) *Service {
	return &Service{
		Config: config,
	}
}

// NewPlayer is constractor of *Player
func (s *Service) NewPlayer(name string, fixed rating.Rating, fixedAt time.Time) *Player {
	return &Player{
		name:      name,
		estimated: rating.NewEstimated(fixed),
		fixedAt:   fixedAt.Truncate(s.Config.RatingPeriod),
	}
}

// NewDefaultPlayer is factory of default player
func (s *Service) NewDefaultPlayer(name string) *Player {
	return s.NewPlayer(
		name,
		rating.Default(s.Config.InitialVolatility()),
		s.Config.Now(),
	)
}

// Players is an array of players
type Players []*Player

// NewTeam is constractor of *Team
func (s *Service) NewTeam(name string, members Players) *Team {
	return &Team{
		name:    name,
		members: members,
	}
}

// NewMatch creates a new Match model from a given Team / Player
func (s *Service) NewMatch(elements ...Element) (*Match, error) {
	if len(elements) < 2 {
		return nil, errors.New("two or more elements are required for the match")
	}
	scores := make(map[Element]float64, len(elements))
	for _, element := range elements {
		if element == nil {
			return nil, errors.New("ratingutil: nil element")
		}
		if _, exists := scores[element]; exists {
			return nil, errors.New("ratingutil: duplicate element")
		}
		scores[element] = 0.0
	}
	return &Match{
		scores:        scores,
		applyStrategy: s.Config.DefaultApplyStrategy,
	}, nil
}

// ApplyWithTime is a function for apply Match for Team/Player outcome.
func (s *Service) ApplyWithTime(match *Match, outcomeAt time.Time) error {
	return match.Apply(outcomeAt, s.Config)
}

// Apply is a function for apply Match for Team/Player outcome.
func (s *Service) Apply(match *Match) error {
	return s.ApplyWithTime(match, s.Config.Now())
}
