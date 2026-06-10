package reservation

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"
)

type Reservation struct {
	ID           string
	Phone        string
	Name         string
	Date         time.Time
	TimeSlot     string
	TableType    ticket.QueueType
	TableSize    table.TableSize
	RoomType     table.RoomType
	PartySize    int
	Status       ReservationStatus
	CreatedAt    time.Time
	CheckedInAt  time.Time
	TableID      string
}

type ReservationStatus string

const (
	StatusReserved  ReservationStatus = "reserved"
	StatusCheckedIn ReservationStatus = "checked_in"
	StatusCancelled ReservationStatus = "cancelled"
	StatusNoShow    ReservationStatus = "no_show"
)

type Manager struct {
	reservations sync.Map
}

var (
	ErrReservationNotFound = errors.New("reservation not found")
	ErrInvalidDateRange    = errors.New("reservation date must be within 1-7 days")
	ErrAlreadyCheckedIn    = errors.New("reservation already checked in")
)

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) CreateReservation(phone, name string, date time.Time, timeSlot string, tableType ticket.QueueType, tableSize table.TableSize, roomType table.RoomType, partySize int) (*Reservation, error) {
	today := time.Now().Truncate(24 * time.Hour)
	reserveDate := date.Truncate(24 * time.Hour)

	daysDiff := int(reserveDate.Sub(today).Hours() / 24)
	if daysDiff < 1 || daysDiff > 7 {
		return nil, ErrInvalidDateRange
	}

	id := fmt.Sprintf("RES-%d", time.Now().UnixNano())

	r := &Reservation{
		ID:        id,
		Phone:     phone,
		Name:      name,
		Date:      reserveDate,
		TimeSlot:  timeSlot,
		TableType: tableType,
		TableSize: tableSize,
		RoomType:  roomType,
		PartySize: partySize,
		Status:    StatusReserved,
		CreatedAt: time.Now(),
	}

	m.reservations.Store(id, r)
	return r, nil
}

func (m *Manager) GetReservation(id string) (*Reservation, bool) {
	val, ok := m.reservations.Load(id)
	if !ok {
		return nil, false
	}
	return val.(*Reservation), true
}

func (m *Manager) FindByPhone(phone string) []*Reservation {
	var results []*Reservation
	m.reservations.Range(func(key, value interface{}) bool {
		r := value.(*Reservation)
		if r.Phone == phone {
			results = append(results, r)
		}
		return true
	})
	return results
}

func (m *Manager) CheckIn(reservationID, tableID string) (*Reservation, error) {
	r, ok := m.GetReservation(reservationID)
	if !ok {
		return nil, ErrReservationNotFound
	}

	if r.Status != StatusReserved {
		return nil, ErrAlreadyCheckedIn
	}

	r.Status = StatusCheckedIn
	r.CheckedInAt = time.Now()
	r.TableID = tableID

	return r, nil
}

func (m *Manager) Cancel(reservationID string) error {
	r, ok := m.GetReservation(reservationID)
	if !ok {
		return ErrReservationNotFound
	}

	r.Status = StatusCancelled
	return nil
}

func (m *Manager) GetTodayReservations() []*Reservation {
	today := time.Now().Truncate(24 * time.Hour)
	var results []*Reservation

	m.reservations.Range(func(key, value interface{}) bool {
		r := value.(*Reservation)
		if r.Date.Truncate(24 * time.Hour).Equal(today) {
			results = append(results, r)
		}
		return true
	})

	return results
}

func (m *Manager) GetAllReservations() []*Reservation {
	var results []*Reservation
	m.reservations.Range(func(key, value interface{}) bool {
		results = append(results, value.(*Reservation))
		return true
	})
	return results
}
