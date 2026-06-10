package handler

import (
	"net/http"

	"restaurant-queue/internal/middleware"
	"restaurant-queue/internal/ticket"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetQueueStatus(c *gin.Context) {
	queueType := ticket.QueueType(c.Query("type"))
	isManager := middleware.IsManager(c)

	if queueType != "" {
		status := h.getQueueStatusByType(queueType, isManager)
		c.JSON(http.StatusOK, gin.H{"queue": status})
		return
	}

	statuses := make([]QueueStatus, 0)
	for _, qt := range []ticket.QueueType{ticket.TypeDineIn, ticket.TypeRoom, ticket.TypeTakeaway} {
		statuses = append(statuses, h.getQueueStatusByType(qt, isManager))
	}

	c.JSON(http.StatusOK, gin.H{"queues": statuses})
}

func (h *Handler) getQueueStatusByType(queueType ticket.QueueType, isManager bool) QueueStatus {
	tickets := h.QueueManager.GetQueue(queueType)
	snapshots := make([]ticket.TicketSnapshot, 0, len(tickets))
	for _, t := range tickets {
		snapshots = append(snapshots, t.Snapshot(isManager))
	}

	currentNumber := ""
	calledTickets := h.CallManager.GetCalledTickets()
	for _, ct := range calledTickets {
		t, ok := h.TicketManager.GetTicket(ct.TicketID)
		if ok && t.Type == queueType {
			currentNumber = t.Number
			break
		}
	}

	return QueueStatus{
		Type:    queueType,
		Waiting: h.QueueManager.GetQueueLength(queueType),
		Current: currentNumber,
		Tickets: snapshots,
	}
}

func (h *Handler) GetPosition(c *gin.Context) {
	id := c.Param("id")
	t, ok := h.TicketManager.GetTicket(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "ticket not found"})
		return
	}

	position := h.QueueManager.GetPosition(t)
	waitEstimate := 0
	if position >= 0 {
		waitEstimate = (position + 1) * 15
	}

	c.JSON(http.StatusOK, gin.H{
		"number":            t.Number,
		"position":          position,
		"waitEstimateMinutes": waitEstimate,
		"status":            t.Status,
	})
}
