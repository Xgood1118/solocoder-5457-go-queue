package queue

import (
	"errors"
	"sync"
	"time"

	"restaurant-queue/internal/config"
	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"
)

type Manager struct {
	dineInQueue   []*ticket.Ticket
	roomQueue     []*ticket.Ticket
	takeawayQueue []*ticket.Ticket
	mu            sync.Mutex
	rateLimiter   *RateLimiter
	tableManager  *table.Manager
	ticketManager *ticket.Manager
}

type RateLimiter struct {
	lastCallTime map[ticket.QueueType]time.Time
	callCount    map[ticket.QueueType]int
	mu           sync.Mutex
}

var (
	ErrQueueEmpty   = errors.New("queue is empty")
	ErrRateLimited  = errors.New("rate limited, please wait")
)

func NewManager(tableMgr *table.Manager, ticketMgr *ticket.Manager) *Manager {
	return &Manager{
		dineInQueue:   make([]*ticket.Ticket, 0),
		roomQueue:     make([]*ticket.Ticket, 0),
		takeawayQueue: make([]*ticket.Ticket, 0),
		rateLimiter: &RateLimiter{
			lastCallTime: make(map[ticket.QueueType]time.Time),
			callCount:    make(map[ticket.QueueType]int),
		},
		tableManager:  tableMgr,
		ticketManager: ticketMgr,
	}
}

func (m *Manager) Enqueue(t *ticket.Ticket) {
	m.mu.Lock()
	defer m.mu.Unlock()

	switch t.Type {
	case ticket.TypeDineIn:
		if t.IsVIP {
			inserted := false
			for i, existing := range m.dineInQueue {
				if !existing.IsVIP {
					m.dineInQueue = append(m.dineInQueue[:i], append([]*ticket.Ticket{t}, m.dineInQueue[i:]...)...)
					inserted = true
					break
				}
			}
			if !inserted {
				m.dineInQueue = append(m.dineInQueue, t)
			}
			m.ticketManager.MarkVIPSkip(t.ID, "system")
		} else {
			m.dineInQueue = append(m.dineInQueue, t)
		}
	case ticket.TypeRoom:
		if t.IsVIP {
			inserted := false
			for i, existing := range m.roomQueue {
				if !existing.IsVIP {
					m.roomQueue = append(m.roomQueue[:i], append([]*ticket.Ticket{t}, m.roomQueue[i:]...)...)
					inserted = true
					break
				}
			}
			if !inserted {
				m.roomQueue = append(m.roomQueue, t)
			}
			m.ticketManager.MarkVIPSkip(t.ID, "system")
		} else {
			m.roomQueue = append(m.roomQueue, t)
		}
	case ticket.TypeTakeaway:
		m.takeawayQueue = append(m.takeawayQueue, t)
	}
}

func (m *Manager) Dequeue(queueType ticket.QueueType, operator string) (*ticket.Ticket, error) {
	if config.AppConfig.RateLimit.WeekendEnabled && isWeekend() {
		if !m.rateLimiter.Allow(queueType) {
			return nil, ErrRateLimited
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	var t *ticket.Ticket
	switch queueType {
	case ticket.TypeDineIn:
		if len(m.dineInQueue) == 0 {
			return nil, ErrQueueEmpty
		}
		t, m.dineInQueue = m.dineInQueue[0], m.dineInQueue[1:]
	case ticket.TypeRoom:
		if len(m.roomQueue) == 0 {
			return nil, ErrQueueEmpty
		}
		t, m.roomQueue = m.roomQueue[0], m.roomQueue[1:]
	case ticket.TypeTakeaway:
		if len(m.takeawayQueue) == 0 {
			return nil, ErrQueueEmpty
		}
		t, m.takeawayQueue = m.takeawayQueue[0], m.takeawayQueue[1:]
	}

	return t, nil
}

func (m *Manager) FindNextMatchable(queueType ticket.QueueType, partySize int, roomType table.RoomType) (*ticket.Ticket, int, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var queue []*ticket.Ticket
	switch queueType {
	case ticket.TypeDineIn:
		queue = m.dineInQueue
	case ticket.TypeRoom:
		queue = m.roomQueue
	case ticket.TypeTakeaway:
		queue = m.takeawayQueue
	}

	for idx, t := range queue {
		if queueType == ticket.TypeDineIn {
			if canSit(t.PartySize, partySize) {
				return t, idx, true
			}
		} else if queueType == ticket.TypeRoom {
			if t.RoomType == roomType {
				return t, idx, true
			}
		} else {
			return t, idx, true
		}
	}
	return nil, -1, false
}

func canSit(partySize, tableSeats int) bool {
	switch {
	case tableSeats == 2:
		return partySize == 2
	case tableSeats == 4:
		return partySize >= 3 && partySize <= 4
	case tableSeats >= 6:
		return partySize >= 5
	default:
		return false
	}
}

func (m *Manager) RemoveTicket(queueType ticket.QueueType, ticketID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	var queue *[]*ticket.Ticket
	switch queueType {
	case ticket.TypeDineIn:
		queue = &m.dineInQueue
	case ticket.TypeRoom:
		queue = &m.roomQueue
	case ticket.TypeTakeaway:
		queue = &m.takeawayQueue
	default:
		return false
	}

	for i, t := range *queue {
		if t.ID == ticketID {
			*queue = append((*queue)[:i], (*queue)[i+1:]...)
			return true
		}
	}
	return false
}

func (m *Manager) GetQueue(queueType ticket.QueueType) []*ticket.Ticket {
	m.mu.Lock()
	defer m.mu.Unlock()

	var queue []*ticket.Ticket
	switch queueType {
	case ticket.TypeDineIn:
		queue = make([]*ticket.Ticket, len(m.dineInQueue))
		copy(queue, m.dineInQueue)
	case ticket.TypeRoom:
		queue = make([]*ticket.Ticket, len(m.roomQueue))
		copy(queue, m.roomQueue)
	case ticket.TypeTakeaway:
		queue = make([]*ticket.Ticket, len(m.takeawayQueue))
		copy(queue, m.takeawayQueue)
	}
	return queue
}

func (m *Manager) GetQueueLength(queueType ticket.QueueType) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	switch queueType {
	case ticket.TypeDineIn:
		return len(m.dineInQueue)
	case ticket.TypeRoom:
		return len(m.roomQueue)
	case ticket.TypeTakeaway:
		return len(m.takeawayQueue)
	default:
		return 0
	}
}

func (m *Manager) GetPosition(t *ticket.Ticket) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	var queue []*ticket.Ticket
	switch t.Type {
	case ticket.TypeDineIn:
		queue = m.dineInQueue
	case ticket.TypeRoom:
		queue = m.roomQueue
	case ticket.TypeTakeaway:
		queue = m.takeawayQueue
	}

	for i, item := range queue {
		if item.ID == t.ID {
			return i
		}
	}
	return -1
}

func (rl *RateLimiter) Allow(queueType ticket.QueueType) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	lastTime, ok := rl.lastCallTime[queueType]

	if !ok || now.Sub(lastTime) >= time.Minute {
		rl.lastCallTime[queueType] = now
		rl.callCount[queueType] = 1
		return true
	}

	limit := config.AppConfig.RateLimit.WeekendCallsPerMinute
	if rl.callCount[queueType] < limit {
		rl.callCount[queueType]++
		return true
	}

	return false
}

func isWeekend() bool {
	day := time.Now().Weekday()
	return day == time.Saturday || day == time.Sunday
}
