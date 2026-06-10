package handler

import (
	"net/http"
	"time"

	"restaurant-queue/internal/middleware"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetTodayStats(c *gin.Context) {
	stats := h.StatsManager.GetTodayStats()
	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

func (h *Handler) GetStatsByDate(c *gin.Context) {
	dateStr := c.Param("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	stats := h.StatsManager.GetStatsByDate(date)
	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

func (h *Handler) GetStatsRange(c *gin.Context) {
	startStr := c.Query("start")
	endStr := c.Query("end")

	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start date format"})
		return
	}

	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end date format"})
		return
	}

	stats := h.StatsManager.GetStatsRange(start, end)
	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

func (h *Handler) GetVIPReport(c *gin.Context) {
	if !middleware.IsManager(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "manager permission required"})
		return
	}

	tickets := h.TicketManager.GetAllTickets()
	vipSkips := make([]map[string]interface{}, 0)
	vipCount := 0

	for _, t := range tickets {
		if t.VIPSkip {
			vipCount++
			for _, h := range t.History {
				if h.IsVIPSkip {
					vipSkips = append(vipSkips, map[string]interface{}{
						"ticketId":  t.ID,
						"number":    t.Number,
						"type":      t.Type,
						"phone":     t.Phone,
						"timestamp": h.Timestamp,
						"operator":  h.Operator,
					})
					break
				}
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"totalVIPSkips": vipCount,
		"details":       vipSkips,
	})
}
