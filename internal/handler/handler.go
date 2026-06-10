package handler

import (
	"sync"
	"time"

	"restaurant-queue/internal/call"
	"restaurant-queue/internal/queue"
	"restaurant-queue/internal/reservation"
	"restaurant-queue/internal/sms"
	"restaurant-queue/internal/stats"
	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"
	ws "restaurant-queue/internal/websocket"
)

type Handler struct {
	TicketManager      *ticket.Manager
	TableManager       *table.Manager
	QueueManager       *queue.Manager
	CallManager        *call.Manager
	ReservationManager *reservation.Manager
	StatsManager       *stats.Manager
	SMSNotifier        sms.Notifier
	Hub                *ws.Hub
	seatedTickets      map[string]*time.Timer
	seatedMu           sync.Mutex
}

func NewHandler(
	ticketMgr *ticket.Manager,
	tableMgr *table.Manager,
	queueMgr *queue.Manager,
	callMgr *call.Manager,
	reservationMgr *reservation.Manager,
	statsMgr *stats.Manager,
	smsNotifier sms.Notifier,
	hub *ws.Hub,
) *Handler {
	h := &Handler{
		TicketManager:      ticketMgr,
		TableManager:       tableMgr,
		QueueManager:       queueMgr,
		CallManager:        callMgr,
		ReservationManager: reservationMgr,
		StatsManager:       statsMgr,
		SMSNotifier:        smsNotifier,
		Hub:                hub,
		seatedTickets:      make(map[string]*time.Timer),
	}

	callMgr.SetOnCall(h.onTicketCalled)
	callMgr.SetOnExpire(h.onTicketExpired)
	callMgr.SetOnSeated(h.onTicketSeated)

	return h
}

type QueueStatus struct {
	Type     ticket.QueueType   `json:"type"`
	Waiting  int                `json:"waiting"`
	Current  string             `json:"current"`
	Tickets  []ticket.TicketSnapshot `json:"tickets,omitempty"`
}
