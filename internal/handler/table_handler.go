package handler

import (
	"net/http"

	"restaurant-queue/internal/middleware"
	"restaurant-queue/internal/table"

	"github.com/gin-gonic/gin"
)

type AddTableRequest struct {
	Type     table.TableType `json:"type" binding:"required"`
	Size     table.TableSize `json:"size"`
	RoomType table.RoomType  `json:"roomType"`
	Count    int             `json:"count" binding:"required,min=1"`
}

func (h *Handler) ListTables(c *gin.Context) {
	tables := h.TableManager.GetAllTables()

	isManager := middleware.IsManager(c)
	result := make([]map[string]interface{}, 0, len(tables))
	for _, t := range tables {
		item := map[string]interface{}{
			"id":       t.ID,
			"type":     t.Type,
			"size":     t.Size,
			"roomType": t.RoomType,
			"status":   t.Status,
		}
		if isManager {
			item["todayTurns"] = t.TodayTurns
			item["currentTicketId"] = t.CurrentTicketID
		}
		result = append(result, item)
	}

	c.JSON(http.StatusOK, gin.H{"tables": result})
}

func (h *Handler) AddTable(c *gin.Context) {
	var req AddTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Type == table.TypeDineIn && req.Size == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "size required for dine-in table"})
		return
	}
	if req.Type == table.TypeRoom && req.RoomType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "roomType required for room table"})
		return
	}

	added := make([]string, 0)
	for i := 1; i <= req.Count; i++ {
		id := table.GenerateTableID(i, req.Type, req.Size, req.RoomType)
		tbl := &table.Table{
			ID:       id,
			Type:     req.Type,
			Size:     req.Size,
			RoomType: req.RoomType,
			Status:   table.StatusIdle,
		}
		h.TableManager.AddTable(tbl)
		added = append(added, id)
	}

	c.JSON(http.StatusOK, gin.H{
		"added":   added,
		"message": "tables added successfully",
	})
}

func (h *Handler) GetTable(c *gin.Context) {
	id := c.Param("id")
	t, ok := h.TableManager.GetTable(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "table not found"})
		return
	}

	isManager := middleware.IsManager(c)
	result := map[string]interface{}{
		"id":       t.ID,
		"type":     t.Type,
		"size":     t.Size,
		"roomType": t.RoomType,
		"status":   t.Status,
	}
	if isManager {
		result["todayTurns"] = t.TodayTurns
		result["currentTicketId"] = t.CurrentTicketID
		result["calledAt"] = t.CalledAt
		result["seatedAt"] = t.SeatedAt
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) ReleaseTable(c *gin.Context) {
	id := c.Param("id")
	operator := middleware.GetUserID(c)

	if err := h.TableManager.ReleaseTable(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "released", "operator": operator})
}
