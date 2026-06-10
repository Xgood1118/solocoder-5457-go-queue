package handler

import (
	"net/http"

	"restaurant-queue/internal/middleware"
	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"

	"github.com/gin-gonic/gin"
)

type CreateTicketRequest struct {
	Type      ticket.QueueType `json:"type" binding:"required"`
	PartySize int              `json:"partySize"`
	RoomType  table.RoomType   `json:"roomType"`
	Phone     string           `json:"phone"`
	IsVIP     bool             `json:"isVIP"`
}

type TicketResponse struct {
	Ticket      ticket.TicketSnapshot `json:"ticket"`
	WaitAhead   int                   `json:"waitAhead"`
	WaitEstimate int                  `json:"waitEstimateMinutes"`
}

func (h *Handler) CreateTicket(c *gin.Context) {
	var req CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	partySize := req.PartySize
	if req.Type == ticket.TypeDineIn {
		validSizes := []int{2, 3, 4, 6, 8}
		valid := false
		for _, s := range validSizes {
			if partySize == s {
				valid = true
				break
			}
		}
		if !valid {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid party size, must be 2, 3, 4, 6, or 8"})
			return
		}
	}

	if req.Type == ticket.TypeRoom && req.RoomType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "room type required for room queue"})
		return
	}

	t := h.TicketManager.CreateTicket(req.Type, partySize, req.RoomType, req.Phone, req.IsVIP)
	h.QueueManager.Enqueue(t)
	h.StatsManager.RecordTicketCreated(t)

	isManager := middleware.IsManager(c)
	waitAhead := h.QueueManager.GetPosition(t) + 1
	waitEstimate := waitAhead * 15

	c.JSON(http.StatusOK, TicketResponse{
		Ticket:       t.Snapshot(isManager),
		WaitAhead:    waitAhead - 1,
		WaitEstimate: waitEstimate,
	})

	h.Hub.Broadcast("queue_update", map[string]interface{}{
		"type": req.Type,
	})
}

func (h *Handler) GetTicket(c *gin.Context) {
	id := c.Param("id")
	t, ok := h.TicketManager.GetTicket(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	isManager := middleware.IsManager(c)
	waitAhead := h.QueueManager.GetPosition(t)

	var waitEstimate int
	if waitAhead >= 0 {
		waitEstimate = (waitAhead + 1) * 15
	}

	c.JSON(http.StatusOK, gin.H{
		"ticket":            t.Snapshot(isManager),
		"waitAhead":         waitAhead,
		"waitEstimateMinutes": waitEstimate,
	})
}

func (h *Handler) CancelTicket(c *gin.Context) {
	id := c.Param("id")
	operator := middleware.GetUserID(c)

	if err := h.CallManager.CancelTicket(id, operator); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "cancelled"})

	t, _ := h.TicketManager.GetTicket(id)
	if t != nil {
		h.Hub.Broadcast("queue_update", map[string]interface{}{
			"type": t.Type,
		})
	}
}

func (h *Handler) ListTickets(c *gin.Context) {
	status := c.Query("status")
	queueType := c.Query("type")
	isManager := middleware.IsManager(c)

	var tickets []*ticket.Ticket
	if status != "" {
		tickets = h.TicketManager.GetTicketsByStatus(ticket.TicketStatus(status))
	} else {
		tickets = h.TicketManager.GetAllTickets()
	}

	if queueType != "" {
		var filtered []*ticket.Ticket
		for _, t := range tickets {
			if string(t.Type) == queueType {
				filtered = append(filtered, t)
			}
		}
		tickets = filtered
	}

	snapshots := make([]ticket.TicketSnapshot, 0, len(tickets))
	for _, t := range tickets {
		snapshots = append(snapshots, t.Snapshot(isManager))
	}

	c.JSON(http.StatusOK, gin.H{"tickets": snapshots})
}

func (h *Handler) GetTicketHistory(c *gin.Context) {
	id := c.Param("id")
	t, ok := h.TicketManager.GetTicket(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	isManager := middleware.IsManager(c)

	if isManager {
		c.JSON(http.StatusOK, gin.H{"history": t.History})
	} else {
		publicHistory := make([]map[string]interface{}, 0)
		for _, h := range t.History {
			if !h.IsVIPSkip {
				publicHistory = append(publicHistory, map[string]interface{}{
					"timestamp": h.Timestamp,
					"status":    h.Status,
					"note":      h.Note,
				})
			}
		}
		c.JSON(http.StatusOK, gin.H{"history": publicHistory})
	}
}
