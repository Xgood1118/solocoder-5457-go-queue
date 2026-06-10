package stats

import (
	"sync"
	"time"

	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"
)

type DailyStats struct {
	Date               time.Time
	TotalTickets       int
	ExpiredTickets     int
	SeatedTickets      int
	TotalWaitSeconds   int
	TurnoverPerTable   map[string]int
}

type Manager struct {
	dailyStats map[string]*DailyStats
	mu         sync.Mutex
}

func NewManager() *Manager {
	return &Manager{
		dailyStats: make(map[string]*DailyStats),
	}
}

func (m *Manager) RecordTicketCreated(t *ticket.Ticket) {
	m.mu.Lock()
	defer m.mu.Unlock()

	dateKey := getDateKey(t.CreatedAt)
	stats := m.getOrCreateStats(dateKey)
	stats.TotalTickets++
}

func (m *Manager) RecordTicketSeated(t *ticket.Ticket) {
	m.mu.Lock()
	defer m.mu.Unlock()

	dateKey := getDateKey(t.CreatedAt)
	stats := m.getOrCreateStats(dateKey)
	stats.SeatedTickets++
	stats.TotalWaitSeconds += int(t.SeatedAt.Sub(t.CreatedAt).Seconds())
}

func (m *Manager) RecordTicketExpired(t *ticket.Ticket) {
	m.mu.Lock()
	defer m.mu.Unlock()

	dateKey := getDateKey(t.CreatedAt)
	stats := m.getOrCreateStats(dateKey)
	stats.ExpiredTickets++
}

func (m *Manager) RecordTableTurnover(tbl *table.Table) {
	m.mu.Lock()
	defer m.mu.Unlock()

	dateKey := getDateKey(time.Now())
	stats := m.getOrCreateStats(dateKey)
	if stats.TurnoverPerTable == nil {
		stats.TurnoverPerTable = make(map[string]int)
	}
	stats.TurnoverPerTable[tbl.ID]++
}

func (m *Manager) GetTodayStats() *DailyStatsSummary {
	m.mu.Lock()
	defer m.mu.Unlock()

	dateKey := getDateKey(time.Now())
	stats := m.getOrCreateStats(dateKey)

	return m.summarize(stats)
}

func (m *Manager) GetStatsByDate(date time.Time) *DailyStatsSummary {
	m.mu.Lock()
	defer m.mu.Unlock()

	dateKey := getDateKey(date)
	stats := m.getOrCreateStats(dateKey)

	return m.summarize(stats)
}

func (m *Manager) GetStatsRange(startDate, endDate time.Time) []*DailyStatsSummary {
	m.mu.Lock()
	defer m.mu.Unlock()

	var results []*DailyStatsSummary

	start := startDate.Truncate(24 * time.Hour)
	end := endDate.Truncate(24 * time.Hour)

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateKey := getDateKey(d)
		if stats, ok := m.dailyStats[dateKey]; ok {
			results = append(results, m.summarize(stats))
		}
	}

	return results
}

func (m *Manager) summarize(stats *DailyStats) *DailyStatsSummary {
	avgWaitSeconds := 0
	if stats.SeatedTickets > 0 {
		avgWaitSeconds = stats.TotalWaitSeconds / stats.SeatedTickets
	}

	expireRate := 0.0
	if stats.TotalTickets > 0 {
		expireRate = float64(stats.ExpiredTickets) / float64(stats.TotalTickets)
	}

	avgTurnover := 0.0
	if len(stats.TurnoverPerTable) > 0 {
		total := 0
		for _, turns := range stats.TurnoverPerTable {
			total += turns
		}
		avgTurnover = float64(total) / float64(len(stats.TurnoverPerTable))
	}

	return &DailyStatsSummary{
		Date:               stats.Date,
		TotalTickets:       stats.TotalTickets,
		SeatedTickets:      stats.SeatedTickets,
		ExpiredTickets:     stats.ExpiredTickets,
		AvgWaitSeconds:     avgWaitSeconds,
		ExpireRate:         expireRate,
		AvgTurnoverPerTable: avgTurnover,
		TurnoverPerTable:   stats.TurnoverPerTable,
	}
}

func (m *Manager) getOrCreateStats(dateKey string) *DailyStats {
	if stats, ok := m.dailyStats[dateKey]; ok {
		return stats
	}

	date, _ := time.Parse("2006-01-02", dateKey)
	stats := &DailyStats{
		Date:             date,
		TurnoverPerTable: make(map[string]int),
	}
	m.dailyStats[dateKey] = stats
	return stats
}

func getDateKey(t time.Time) string {
	return t.Format("2006-01-02")
}

type DailyStatsSummary struct {
	Date                time.Time        `json:"date"`
	TotalTickets        int              `json:"totalTickets"`
	SeatedTickets       int              `json:"seatedTickets"`
	ExpiredTickets      int              `json:"expiredTickets"`
	AvgWaitSeconds      int              `json:"avgWaitSeconds"`
	ExpireRate          float64          `json:"expireRate"`
	AvgTurnoverPerTable float64          `json:"avgTurnoverPerTable"`
	TurnoverPerTable    map[string]int   `json:"turnoverPerTable,omitempty"`
}
