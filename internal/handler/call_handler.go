package handler

import (
	"net/http"

	"restaurant-queue/internal/middleware"
	"restaurant-queue/internal/ticket"

	"github.com/gin-gonic/gin"
)

type CallNextRequest struct {
	Type ticket.QueueType `json:"type" form:"type" binding:"required"`
}

type CallResponse struct {
	Ticket ticket.TicketSnapshot `json:"ticket"`
	Table  interface{}           `json:"table,omitempty"`
}

func (h *Handler) CallNext(c *gin.Context) {
	var req CallNextRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	operator := middleware.GetUserID(c)

	t, tbl, err := h.CallManager.CallNext(req.Type, operator)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isManager := middleware.IsManager(c)
	resp := CallResponse{
		Ticket: t.Snapshot(isManager),
	}
	if tbl != nil {
		resp.Table = map[string]interface{}{
			"id":       tbl.ID,
			"type":     tbl.Type,
			"size":     tbl.Size,
			"roomType": tbl.RoomType,
		}
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ConfirmSeat(c *gin.Context) {
	id := c.Param("id")
	operator := middleware.GetUserID(c)

	t, err := h.CallManager.ConfirmSeat(id, operator)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isManager := middleware.IsManager(c)
	c.JSON(http.StatusOK, gin.H{
		"status": "seated",
		"ticket": t.Snapshot(isManager),
	})
}

func (h *Handler) CompleteTicket(c *gin.Context) {
	id := c.Param("id")
	operator := middleware.GetUserID(c)

	if err := h.CallManager.CompleteTicket(id, operator); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.cancelOrderRemind(id)

	t, _ := h.TicketManager.GetTicket(id)
	if t != nil && t.TableID != "" {
		tbl, ok := h.TableManager.GetTable(t.TableID)
		if ok {
			h.StatsManager.RecordTableTurnover(tbl)
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "completed"})
}

func (h *Handler) GetCalledTickets(c *gin.Context) {
	called := h.CallManager.GetCalledTickets()
	isManager := middleware.IsManager(c)

	result := make([]map[string]interface{}, 0, len(called))
	for _, ct := range called {
		t, ok := h.TicketManager.GetTicket(ct.TicketID)
		if !ok {
			continue
		}
		item := map[string]interface{}{
			"ticket":     t.Snapshot(isManager),
			"callCount":  ct.CallCount,
			"lastCallAt": ct.LastCallAt,
		}
		if isManager {
			item["tableId"] = ct.TableID
		}
		result = append(result, item)
	}

	c.JSON(http.StatusOK, gin.H{"called": result})
}
