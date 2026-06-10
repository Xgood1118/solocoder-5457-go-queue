package table

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type TableType string

const (
	TypeDineIn TableType = "dinein"
	TypeRoom   TableType = "room"
)

type TableSize string

const (
	Size2  TableSize = "2"
	Size3  TableSize = "3"
	Size4  TableSize = "4"
	Size6  TableSize = "6"
	Size8  TableSize = "8+"
)

type RoomType string

const (
	RoomSmall  RoomType = "small"
	RoomMedium RoomType = "medium"
	RoomLarge  RoomType = "large"
)

type TableStatus string

const (
	StatusIdle       TableStatus = "idle"
	StatusCalled     TableStatus = "called"
	StatusSeated     TableStatus = "seated"
)

type Table struct {
	ID           string
	Type         TableType
	Size         TableSize
	RoomType     RoomType
	Status       TableStatus
	CurrentTicketID string
	CalledAt     time.Time
	SeatedAt     time.Time
	TodayTurns   int
	mu           sync.Mutex
}

type Manager struct {
	tables sync.Map
	onTableReleased func(tableID string)
}

var (
	ErrTableNotFound = errors.New("table not found")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
	ErrTableNotIdle = errors.New("table is not idle")
)

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) SetOnTableReleased(fn func(tableID string)) {
	m.onTableReleased = fn
}

func (m *Manager) AddTable(table *Table) {
	m.tables.Store(table.ID, table)
}

func (m *Manager) GetTable(id string) (*Table, bool) {
	val, ok := m.tables.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*Table), true
}

func (m *Manager) GetAllTables() []*Table {
	var tables []*Table
	m.tables.Range(func(key, value interface{}) bool {
		tables = append(tables, value.(*Table))
		return true
	})
	return tables
}

func (m *Manager) FindIdleTableBySize(partySize int) (*Table, bool) {
	var targetSize TableSize
	switch {
	case partySize <= 2:
		targetSize = Size2
	case partySize <= 4:
		targetSize = Size4
	case partySize >= 5:
		targetSize = Size6
	}

	var foundTable *Table
	m.tables.Range(func(key, value interface{}) bool {
		t := value.(*Table)
		if t.Type == TypeDineIn && t.Status == StatusIdle {
			if t.Size == targetSize || (targetSize == Size6 && (t.Size == Size6 || t.Size == Size8)) {
				if foundTable == nil || t.Size < foundTable.Size {
					foundTable = t
				}
			}
		}
		return true
	})

	return foundTable, foundTable != nil
}

func (m *Manager) FindIdleRoom(roomType RoomType) (*Table, bool) {
	var foundTable *Table
	m.tables.Range(func(key, value interface{}) bool {
		t := value.(*Table)
		if t.Type == TypeRoom && t.Status == StatusIdle && t.RoomType == roomType {
			foundTable = t
			return false
		}
		return true
	})
	return foundTable, foundTable != nil
}

func (m *Manager) MarkAsCalled(tableID, ticketID string) error {
	t, ok := m.GetTable(tableID)
	if !ok {
		return ErrTableNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.Status != StatusIdle {
		return ErrTableNotIdle
	}

	t.Status = StatusCalled
	t.CurrentTicketID = ticketID
	t.CalledAt = time.Now()
	return nil
}

func (m *Manager) MarkAsSeated(tableID string) error {
	t, ok := m.GetTable(tableID)
	if !ok {
		return ErrTableNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.Status != StatusCalled {
		return ErrInvalidStatusTransition
	}

	t.Status = StatusSeated
	t.SeatedAt = time.Now()
	t.TodayTurns++
	return nil
}

func (m *Manager) ReleaseTable(tableID string) error {
	t, ok := m.GetTable(tableID)
	if !ok {
		return ErrTableNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.Status = StatusIdle
	t.CurrentTicketID = ""
	t.CalledAt = time.Time{}
	t.SeatedAt = time.Time{}

	if m.onTableReleased != nil {
		go m.onTableReleased(tableID)
	}

	return nil
}

func (m *Manager) ReleaseCalledTable(tableID string) error {
	t, ok := m.GetTable(tableID)
	if !ok {
		return ErrTableNotFound
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.Status != StatusCalled {
		return ErrInvalidStatusTransition
	}

	t.Status = StatusIdle
	t.CurrentTicketID = ""
	t.CalledAt = time.Time{}

	if m.onTableReleased != nil {
		go m.onTableReleased(tableID)
	}

	return nil
}

func (s TableSize) Seats() int {
	switch s {
	case Size2:
		return 2
	case Size4:
		return 4
	case Size6:
		return 6
	case Size8:
		return 8
	default:
		return 0
	}
}

func GenerateTableID(index int, tableType TableType, size TableSize, roomType RoomType) string {
	if tableType == TypeDineIn {
		return fmt.Sprintf("D-%s-%03d", size, index)
	}
	return fmt.Sprintf("R-%s-%03d", roomType, index)
}
