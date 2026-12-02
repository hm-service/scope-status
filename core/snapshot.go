package core

import (
	"time"

	"github.com/hm-service/scope-status/i18n"
)

type ServiceStatus struct {
	Service   Service
	Online    bool
	LatencyMs *float64
	Detail    *Text
	Status    string
}

type LinkStatus struct {
	Link       Link
	Online     bool
	LatencyMs  *float64
	Detail     *Text
	Status     string
	FaviconURL *string
}

type Snapshot struct {
	Title       string
	TitleKey    i18n.Key
	Method      string
	GeneratedAt time.Time
	DurationMs  float64
	Reloadable  bool
	ReloadCount int
	Services    []ServiceStatus
	Links       []LinkStatus
}

func (s *Snapshot) TitleText(lang i18n.Lang) string {
	if s.Title != "" {
		return s.Title
	}
	if s.TitleKey != "" {
		return i18n.T(lang, s.TitleKey)
	}
	return i18n.T(lang, i18n.KeyAppTitle)
}
