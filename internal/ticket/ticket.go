package ticket

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"restaurant-queue/internal/table"
)

type QueueType string

const (
	TypeDineIn    QueueType = "dinein"
	TypeRoom      QueueType = "room"
	TypeTakeaway  QueueType = "takeaway"
)

type TicketStatus string

const (
	StatusWaiting   TicketStatus = "waiting"
	StatusCalled    TicketStatus = "called"
	StatusSeated    TicketStatus = "seated"
	StatusExpired   TicketStatus = "expired"
	StatusCancelled TicketStatus = "cancelled"
	StatusCompleted TicketStatus = "completed"
)

type Ticket struct {
	ID             string
	Number         string
	Type           QueueType
	PartySize      int
	RoomType       table.RoomType
	Phone          string
	IsVIP          bool
	VIPSkip        bool
	TableID        string
	TableSize      table.TableSize
	Status         TicketStatus
	CallCount      int
	LastCalledAt   time.Time
	CreatedAt      time.Time
	SeatedAt       time.Time
	History        []TicketHistory
	mu             sync.Mutex
}

type TicketHistory struct {
	Timestamp time.Time
	Status    TicketStatus
	Note      string
	IsVIPSkip bool
	Operator  string
}

type Manager struct {
	tickets       sync.Map
	counters      map[QueueType]*uint64
	countersMu    sync.Mutex
	onTicketExpired func(ticketID string)
}

var (
	ErrTicketNotFound = errors.New("ticket not found")
	ErrInvalidStatus  = errors.New("invalid ticket status")
)

func NewManager() *Manager {
	return &Manager{
		counters: map[QueueType]*uint64{
			TypeDineIn:   new(uint64),
			TypeRoom:     new(uint64),
			TypeTakeaway: new(uint64),
		},
	}
}

func (m *Manager) SetOnTicketExpired(fn func(ticketID string)) {
	m.onTicketExpired = fn
}

func (m *Manager) GenerateNumber(queueType QueueType) string {
	m.countersMu.Lock()
	defer m.countersMu.Unlock()

	counter := m.counters[queueType]
	num := atomic.AddUint64(counter, 1)

	var prefix string
	switch queueType {
	case TypeDineIn:
		prefix = "A"
	case TypeRoom:
		prefix = "B"
	case TypeTakeaway:
		prefix = "C"
	}

	return fmt.Sprintf("%s%03d", prefix, num)
}

func (m *Manager) CreateTicket(queueType QueueType, partySize int, roomType table.RoomType, phone string, isVIP bool) *Ticket {
	number := m.GenerateNumber(queueType)
	id := fmt.Sprintf("%s-%d", number, time.Now().UnixNano())

	t := &Ticket{
		ID:        id,
		Number:    number,
		Type:      queueType,
		PartySize: partySize,
		RoomType:  roomType,
		Phone:     phone,
		IsVIP:     isVIP,
		Status:    StatusWaiting,
		CreatedAt: time.Now(),
		History: []TicketHistory{
			{
				Timestamp: time.Now(),
				Status:    StatusWaiting,
				Note:      "取号成功",
			},
		},
	}

	m.tickets.Store(id, t)
	return t
}

func (m *Manager) GetTicket(id string) (*Ticket, bool) {
	val, ok := m.tickets.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*Ticket), true
}

func (m *Manager) GetAllTickets() []*Ticket {
	var tickets []*Ticket
	m.tickets.Range(func(key, value interface{}) bool {
		tickets = append(tickets, value.(*Ticket))
		return true
	})
	return tickets
}

func (m *Manager) GetTicketsByStatus(status TicketStatus) []*Ticket {
	var tickets []*Ticket
	m.tickets.Range(func(key, value interface{}) bool {
		t := value.(*Ticket)
		if t.Status == status {
			tickets = append(tickets, t)
		}
		return true
	})
	return tickets
}

func (m *Manager) MarkAsCalled(ticketID, tableID string, tableSize table.TableSize, operator string) error {
	t, ok := m.GetTicket(ticketID)
	if !ok {
		return ErrTicketNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.Status != StatusWaiting && t.Status != StatusCalled {
		return ErrInvalidStatus
	}

	t.Status = StatusCalled
	t.TableID = tableID
	t.TableSize = tableSize
	t.CallCount++
	t.LastCalledAt = time.Now()
	t.History = append(t.History, TicketHistory{
		Timestamp: time.Now(),
		Status:    StatusCalled,
		Note:      fmt.Sprintf("叫号第%d次", t.CallCount),
		Operator:  operator,
	})

	return nil
}

func (m *Manager) MarkVIPSkip(ticketID, operator string) error {
	t, ok := m.GetTicket(ticketID)
	if !ok {
		return ErrTicketNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.VIPSkip = true
	t.History = append(t.History, TicketHistory{
		Timestamp: time.Now(),
		Status:    t.Status,
		Note:      "VIP 插队",
		IsVIPSkip: true,
		Operator:  operator,
	})

	return nil
}

func (m *Manager) MarkAsSeated(ticketID, operator string) error {
	t, ok := m.GetTicket(ticketID)
	if !ok {
		return ErrTicketNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.Status != StatusCalled {
		return ErrInvalidStatus
	}

	t.Status = StatusSeated
	t.SeatedAt = time.Now()
	t.History = append(t.History, TicketHistory{
		Timestamp: time.Now(),
		Status:    StatusSeated,
		Note:      "客人入座",
		Operator:  operator,
	})

	return nil
}

func (m *Manager) MarkAsExpired(ticketID, operator string) error {
	t, ok := m.GetTicket(ticketID)
	if !ok {
		return ErrTicketNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.Status = StatusExpired
	t.History = append(t.History, TicketHistory{
		Timestamp: time.Now(),
		Status:    StatusExpired,
		Note:      "号码已过号作废",
		Operator:  operator,
	})

	if m.onTicketExpired != nil {
		go m.onTicketExpired(ticketID)
	}

	return nil
}

func (m *Manager) MarkAsCancelled(ticketID, operator string) error {
	t, ok := m.GetTicket(ticketID)
	if !ok {
		return ErrTicketNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.Status = StatusCancelled
	t.History = append(t.History, TicketHistory{
		Timestamp: time.Now(),
		Status:    StatusCancelled,
		Note:      "客人取消取号",
		Operator:  operator,
	})

	return nil
}

func (m *Manager) MarkAsCompleted(ticketID, operator string) error {
	t, ok := m.GetTicket(ticketID)
	if !ok {
		return ErrTicketNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.Status != StatusSeated {
		return ErrInvalidStatus
	}

	t.Status = StatusCompleted
	t.History = append(t.History, TicketHistory{
		Timestamp: time.Now(),
		Status:    StatusCompleted,
		Note:      "用餐结束离店",
		Operator:  operator,
	})

	return nil
}

func (m *Manager) GetWaitTimeEstimate(ticket *Ticket) time.Duration {
	aheadCount := m.GetWaitingCountAhead(ticket)
	return time.Duration(aheadCount*15) * time.Minute
}

func (m *Manager) GetWaitingCountAhead(ticket *Ticket) int {
	count := 0
	m.tickets.Range(func(key, value interface{}) bool {
		t := value.(*Ticket)
		if t.Type == ticket.Type && t.Status == StatusWaiting && t.CreatedAt.Before(ticket.CreatedAt) {
			count++
		}
		return true
	})
	return count
}

func (t *Ticket) WaitDuration() time.Duration {
	if t.Status == StatusSeated || t.Status == StatusCompleted {
		return t.SeatedAt.Sub(t.CreatedAt)
	}
	return time.Since(t.CreatedAt)
}

func (t *Ticket) Snapshot(isManager bool) TicketSnapshot {
	snap := TicketSnapshot{
		ID:          t.ID,
		Number:      t.Number,
		Type:        t.Type,
		PartySize:   t.PartySize,
		RoomType:    t.RoomType,
		TableSize:   t.TableSize,
		Status:      t.Status,
		CallCount:   t.CallCount,
		CreatedAt:   t.CreatedAt,
		SeatedAt:    t.SeatedAt,
		WaitSeconds: int(t.WaitDuration().Seconds()),
	}
	if isManager {
		snap.IsVIP = t.IsVIP
		snap.VIPSkip = t.VIPSkip
		snap.TableID = t.TableID
		snap.Phone = t.Phone
	}
	return snap
}

type TicketSnapshot struct {
	ID          string            `json:"id"`
	Number      string            `json:"number"`
	Type        QueueType         `json:"type"`
	PartySize   int               `json:"partySize"`
	RoomType    table.RoomType    `json:"roomType,omitempty"`
	TableSize   table.TableSize   `json:"tableSize,omitempty"`
	Status      TicketStatus      `json:"status"`
	CallCount   int               `json:"callCount"`
	IsVIP       bool              `json:"isVIP,omitempty"`
	VIPSkip     bool              `json:"vipSkip,omitempty"`
	TableID     string            `json:"tableId,omitempty"`
	Phone       string            `json:"phone,omitempty"`
	CreatedAt   time.Time         `json:"createdAt"`
	SeatedAt    time.Time         `json:"seatedAt,omitempty"`
	WaitSeconds int               `json:"waitSeconds"`
}
