package call

import (
	"errors"
	"sync"
	"time"

	"restaurant-queue/internal/config"
	"restaurant-queue/internal/queue"
	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"
)

type Manager struct {
	queueManager  *queue.Manager
	tableManager  *table.Manager
	ticketManager *ticket.Manager
	calledTickets map[string]*CalledTicket
	mu            sync.Mutex
	onCall        func(t *ticket.Ticket, tbl *table.Table)
	onExpire      func(t *ticket.Ticket)
	onSeated      func(t *ticket.Ticket)
}

type CalledTicket struct {
	TicketID      string
	TableID       string
	CallCount     int
	LastCallAt    time.Time
	timer         *time.Timer
	tableWaitTimer *time.Timer
}

var (
	ErrNoAvailableTable   = errors.New("no available table")
	ErrNoWaitingTicket    = errors.New("no waiting ticket")
	ErrNoMatchableTicket  = errors.New("no matchable ticket for this table")
)

func NewManager(queueMgr *queue.Manager, tableMgr *table.Manager, ticketMgr *ticket.Manager) *Manager {
	m := &Manager{
		queueManager:  queueMgr,
		tableManager:  tableMgr,
		ticketManager: ticketMgr,
		calledTickets: make(map[string]*CalledTicket),
	}

	tableMgr.SetOnTableReleased(m.onTableReleased)

	return m
}

func (m *Manager) SetOnCall(fn func(t *ticket.Ticket, tbl *table.Table)) {
	m.onCall = fn
}

func (m *Manager) SetOnExpire(fn func(t *ticket.Ticket)) {
	m.onExpire = fn
}

func (m *Manager) SetOnSeated(fn func(t *ticket.Ticket)) {
	m.onSeated = fn
}

func (m *Manager) CallNext(queueType ticket.QueueType, operator string) (*ticket.Ticket, *table.Table, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var targetTable *table.Table
	var matchedTicket *ticket.Ticket

	switch queueType {
	case ticket.TypeDineIn:
		for _, size := range []table.TableSize{table.Size2, table.Size4, table.Size6, table.Size8} {
			seats := size.Seats()
			if t, idx, ok := m.queueManager.FindNextMatchable(queueType, seats, ""); ok {
				if tbl, ok := m.tableManager.FindIdleTableBySize(t.PartySize); ok {
					matchedTicket = t
					targetTable = tbl
					_ = idx
					break
				}
			}
		}
	case ticket.TypeRoom:
		for _, rt := range []table.RoomType{table.RoomSmall, table.RoomMedium, table.RoomLarge} {
			if t, _, ok := m.queueManager.FindNextMatchable(queueType, 0, rt); ok {
				if tbl, ok := m.tableManager.FindIdleRoom(rt); ok {
					matchedTicket = t
					targetTable = tbl
					break
				}
			}
		}
	case ticket.TypeTakeaway:
		if t, _, ok := m.queueManager.FindNextMatchable(queueType, 0, ""); ok {
			matchedTicket = t
			targetTable = nil
		}
	}

	if matchedTicket == nil {
		return nil, nil, ErrNoMatchableTicket
	}

	if queueType != ticket.TypeTakeaway && targetTable == nil {
		return nil, nil, ErrNoAvailableTable
	}

	m.queueManager.RemoveTicket(queueType, matchedTicket.ID)

	var tableID string
	var tableSize table.TableSize
	if targetTable != nil {
		tableID = targetTable.ID
		tableSize = targetTable.Size
		m.tableManager.MarkAsCalled(targetTable.ID, matchedTicket.ID)
	}

	m.ticketManager.MarkAsCalled(matchedTicket.ID, tableID, tableSize, operator)

	ct := &CalledTicket{
		TicketID:   matchedTicket.ID,
		TableID:    tableID,
		CallCount:  1,
		LastCallAt: time.Now(),
	}

	ct.timer = time.AfterFunc(config.AppConfig.CallConfig.CallInterval, func() {
		m.handleCallTimeout(matchedTicket.ID)
	})

	if tableID != "" {
		ct.tableWaitTimer = time.AfterFunc(config.AppConfig.CallConfig.TableWaitTimeout, func() {
			m.handleTableWaitTimeout(matchedTicket.ID)
		})
	}

	m.calledTickets[matchedTicket.ID] = ct

	if m.onCall != nil {
		go m.onCall(matchedTicket, targetTable)
	}

	return matchedTicket, targetTable, nil
}

func (m *Manager) handleCallTimeout(ticketID string) {
	m.mu.Lock()

	ct, ok := m.calledTickets[ticketID]
	if !ok {
		m.mu.Unlock()
		return
	}

	t, _ := m.ticketManager.GetTicket(ticketID)
	if t == nil {
		m.mu.Unlock()
		return
	}

	if t.Status != ticket.StatusCalled {
		delete(m.calledTickets, ticketID)
		ct.timer.Stop()
		if ct.tableWaitTimer != nil {
			ct.tableWaitTimer.Stop()
		}
		m.mu.Unlock()
		return
	}

	ct.CallCount++
	ct.LastCallAt = time.Now()

	var tableSize table.TableSize
	if ct.TableID != "" {
		if tbl, ok := m.tableManager.GetTable(ct.TableID); ok {
			tableSize = tbl.Size
		}
	}

	m.ticketManager.MarkAsCalled(ticketID, ct.TableID, tableSize, "system")

	if ct.CallCount >= config.AppConfig.CallConfig.MaxCallAttempts {
		m.expireTicket(ticketID, ct)
		m.mu.Unlock()
		return
	}

	ct.timer = time.AfterFunc(config.AppConfig.CallConfig.CallInterval, func() {
		m.handleCallTimeout(ticketID)
	})

	m.mu.Unlock()
}

func (m *Manager) handleTableWaitTimeout(ticketID string) {
	m.mu.Lock()

	ct, ok := m.calledTickets[ticketID]
	if !ok {
		m.mu.Unlock()
		return
	}

	t, _ := m.ticketManager.GetTicket(ticketID)
	if t == nil {
		m.mu.Unlock()
		return
	}

	if t.Status != ticket.StatusCalled {
		if ct.timer != nil {
			ct.timer.Stop()
		}
		if ct.tableWaitTimer != nil {
			ct.tableWaitTimer.Stop()
		}
		delete(m.calledTickets, ticketID)
		m.mu.Unlock()
		return
	}

	if ct.timer != nil {
		ct.timer.Stop()
	}
	if ct.tableWaitTimer != nil {
		ct.tableWaitTimer.Stop()
	}

	m.ticketManager.MarkAsExpired(ticketID, "system")
	if ct.TableID != "" {
		m.tableManager.ReleaseCalledTable(ct.TableID)
	}

	delete(m.calledTickets, ticketID)
	m.mu.Unlock()

	if m.onExpire != nil {
		go m.onExpire(t)
	}
}

func (m *Manager) expireTicket(ticketID string, ct *CalledTicket) {
	t, _ := m.ticketManager.GetTicket(ticketID)
	if t == nil {
		return
	}

	m.ticketManager.MarkAsExpired(ticketID, "system")

	if ct.TableID != "" {
		m.tableManager.ReleaseCalledTable(ct.TableID)
	}

	ct.timer.Stop()
	if ct.tableWaitTimer != nil {
		ct.tableWaitTimer.Stop()
	}
	delete(m.calledTickets, ticketID)

	if m.onExpire != nil {
		go m.onExpire(t)
	}
}

func (m *Manager) ConfirmSeat(ticketID, operator string) (*ticket.Ticket, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ct, ok := m.calledTickets[ticketID]
	if !ok {
		return nil, errors.New("ticket not found in called list")
	}

	if ct.timer != nil {
		ct.timer.Stop()
	}
	if ct.tableWaitTimer != nil {
		ct.tableWaitTimer.Stop()
	}

	if ct.TableID != "" {
		if err := m.tableManager.MarkAsSeated(ct.TableID); err != nil {
			return nil, err
		}
	}

	if err := m.ticketManager.MarkAsSeated(ticketID, operator); err != nil {
		return nil, err
	}

	delete(m.calledTickets, ticketID)

	t, _ := m.ticketManager.GetTicket(ticketID)

	if m.onSeated != nil {
		go m.onSeated(t)
	}

	return t, nil
}

func (m *Manager) CancelTicket(ticketID, operator string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, ok := m.ticketManager.GetTicket(ticketID)
	if !ok {
		return ticket.ErrTicketNotFound
	}

	if ct, ok := m.calledTickets[ticketID]; ok {
		if ct.timer != nil {
			ct.timer.Stop()
		}
		if ct.tableWaitTimer != nil {
			ct.tableWaitTimer.Stop()
		}
		if ct.TableID != "" {
			m.tableManager.ReleaseCalledTable(ct.TableID)
		}
		delete(m.calledTickets, ticketID)
	} else {
		m.queueManager.RemoveTicket(t.Type, ticketID)
	}

	return m.ticketManager.MarkAsCancelled(ticketID, operator)
}

func (m *Manager) CompleteTicket(ticketID, operator string) error {
	t, ok := m.ticketManager.GetTicket(ticketID)
	if !ok {
		return ticket.ErrTicketNotFound
	}

	if t.TableID != "" {
		m.tableManager.ReleaseTable(t.TableID)
	}

	return m.ticketManager.MarkAsCompleted(ticketID, operator)
}

func (m *Manager) onTableReleased(tableID string) {
	tbl, ok := m.tableManager.GetTable(tableID)
	if !ok {
		return
	}

	var queueType ticket.QueueType
	var seats int
	var roomType table.RoomType

	if tbl.Type == table.TypeDineIn {
		queueType = ticket.TypeDineIn
		seats = tbl.Size.Seats()
	} else {
		queueType = ticket.TypeRoom
		roomType = tbl.RoomType
	}

	if _, _, ok := m.queueManager.FindNextMatchable(queueType, seats, roomType); ok {
		// Table just released, try to auto-call next match
		// But respect rate limiting
		go func() {
			// Use a small delay to let things settle
			time.Sleep(500 * time.Millisecond)
			m.CallNext(queueType, "system")
		}()
	}
}

func (m *Manager) GetCalledTickets() []*CalledTicket {
	m.mu.Lock()
	defer m.mu.Unlock()

	result := make([]*CalledTicket, 0, len(m.calledTickets))
	for _, ct := range m.calledTickets {
		result = append(result, ct)
	}
	return result
}
