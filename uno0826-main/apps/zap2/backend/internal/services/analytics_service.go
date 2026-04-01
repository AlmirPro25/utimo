package services

import (
	"encoding/json"
	"strconv"
	"time"

	"manifest-architect/backend/internal/core"
	"manifest-architect/backend/internal/models"
)

type AnalyticsService struct {
	contactRepo core.ContactRepository
	eventRepo   core.FunnelEventRepository
}

func NewAnalyticsService(contactRepo core.ContactRepository, eventRepo core.FunnelEventRepository) *AnalyticsService {
	return &AnalyticsService{contactRepo: contactRepo, eventRepo: eventRepo}
}

func (s *AnalyticsService) GetPerformanceMetrics() (*models.PerformanceMetrics, error) {
	contacts, err := s.contactRepo.List(0, 10000)
	if err != nil {
		return nil, err
	}

	totalLeads := len(contacts)
	totalSales := 0
	engagementBase := 0
	scores := make([]int, 0, 7)

	stageCounts := map[string]int{
		"lead_frio":   0,
		"lead_morno":  0,
		"lead_quente": 0,
		"cliente":     0,
	}

	for i, c := range contacts {
		if c.Stage == string(core.StageClient) {
			totalSales++
		}
		if _, ok := stageCounts[c.Stage]; ok {
			stageCounts[c.Stage]++
		}

		engagementBase += c.PurchaseIntent
		if i < 7 {
			scores = append(scores, c.LeadScore)
		}
	}

	conversion := 0.0
	engagement := 0.0
	if totalLeads > 0 {
		conversion = float64(totalSales) / float64(totalLeads) * 100
		engagement = float64(engagementBase) / float64(totalLeads)
	}

	salesToday := 0
	revenueToday := 0.0
	if s.eventRepo != nil {
		from, to := todayRange()
		events, err := s.eventRepo.ListByTypeBetween("sale_closed", from, to)
		if err == nil {
			salesToday = len(events)
			revenueToday = sumRevenue(events)
		}
	}

	return &models.PerformanceMetrics{
		TotalLeads:       totalLeads,
		TotalSales:       totalSales,
		ConversionRate:   conversion,
		EngagementRate:   engagement,
		SalesToday:       salesToday,
		RevenueToday:     revenueToday,
		RecentLeadScores: scores,
		FunnelChartData: models.FunnelChartData{
			Stages: []string{"Frio", "Morno", "Quente", "Cliente"},
			Data:   []int{stageCounts["lead_frio"], stageCounts["lead_morno"], stageCounts["lead_quente"], stageCounts["cliente"]},
		},
	}, nil
}

func todayRange() (time.Time, time.Time) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return from, from.Add(24 * time.Hour)
}

func sumRevenue(events []models.FunnelEvent) float64 {
	total := 0.0
	for _, ev := range events {
		if ev.Metadata == "" {
			continue
		}
		var meta map[string]any
		if err := json.Unmarshal([]byte(ev.Metadata), &meta); err != nil {
			continue
		}
		total += parseMoney(meta["revenue"])
	}
	return total
}

func parseMoney(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case string:
		f, err := strconv.ParseFloat(n, 64)
		if err == nil {
			return f
		}
	}
	return 0
}
