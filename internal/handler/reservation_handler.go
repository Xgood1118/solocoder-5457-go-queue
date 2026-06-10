package handler

import (
	"net/http"
	"time"

	"restaurant-queue/internal/reservation"
	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"

	"github.com/gin-gonic/gin"
)

type CreateReservationRequest struct {
	Phone     string           `json:"phone" binding:"required"`
	Name      string           `json:"name"`
	Date      string           `json:"date" binding:"required"`
	TimeSlot  string           `json:"timeSlot" binding:"required"`
	TableType ticket.QueueType `json:"tableType" binding:"required"`
	TableSize table.TableSize  `json:"tableSize"`
	RoomType  table.RoomType   `json:"roomType"`
	PartySize int              `json:"partySize" binding:"required,min=1"`
}

type CheckInRequest struct {
	Phone string `json:"phone" binding:"required"`
}

func (h *Handler) CreateReservation(c *gin.Context) {
	var req CreateReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	r, err := h.ReservationManager.CreateReservation(
		req.Phone,
		req.Name,
		date,
		req.TimeSlot,
		req.TableType,
		req.TableSize,
		req.RoomType,
		req.PartySize,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"reservation": r})
}

func (h *Handler) GetReservation(c *gin.Context) {
	id := c.Param("id")
	r, ok := h.ReservationManager.GetReservation(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "reservation not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"reservation": r})
}

func (h *Handler) FindReservationsByPhone(c *gin.Context) {
	phone := c.Query("phone")
	if phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "phone is required"})
		return
	}

	reservations := h.ReservationManager.FindByPhone(phone)
	c.JSON(http.StatusOK, gin.H{"reservations": reservations})
}

func (h *Handler) CheckInReservation(c *gin.Context) {
	var req CheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reservations := h.ReservationManager.FindByPhone(req.Phone)
	if len(reservations) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "no reservation found for this phone"})
		return
	}

	today := time.Now().Truncate(24 * time.Hour)
	var todayReservation *reservation.Reservation
	for _, r := range reservations {
		if r.Date.Truncate(24 * time.Hour).Equal(today) && r.Status == reservation.StatusReserved {
			todayReservation = r
			break
		}
	}

	if todayReservation == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no valid today reservation found"})
		return
	}

	var tableID string
	if todayReservation.TableType == ticket.TypeDineIn {
		if tbl, ok := h.TableManager.FindIdleTableBySize(todayReservation.PartySize); ok {
			tableID = tbl.ID
			h.TableManager.MarkAsCalled(tableID, "reservation-"+todayReservation.ID)
		}
	} else if todayReservation.TableType == ticket.TypeRoom {
		if tbl, ok := h.TableManager.FindIdleRoom(todayReservation.RoomType); ok {
			tableID = tbl.ID
			h.TableManager.MarkAsCalled(tableID, "reservation-"+todayReservation.ID)
		}
	}

	if tableID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no available table right now, please wait"})
		return
	}

	r, err := h.ReservationManager.CheckIn(todayReservation.ID, tableID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.TableManager.MarkAsSeated(tableID)

	c.JSON(http.StatusOK, gin.H{
		"reservation": r,
		"tableId":     tableID,
		"message":     "check-in successful, please be seated",
	})
}

func (h *Handler) CancelReservation(c *gin.Context) {
	id := c.Param("id")
	if err := h.ReservationManager.Cancel(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "cancelled"})
}

func (h *Handler) ListReservations(c *gin.Context) {
	dateStr := c.Query("date")

	var reservations []*reservation.Reservation
	if dateStr != "" {
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format"})
			return
		}
		reservations = filterReservationsByDate(h.ReservationManager.GetAllReservations(), date)
	} else {
		reservations = h.ReservationManager.GetTodayReservations()
	}

	c.JSON(http.StatusOK, gin.H{"reservations": reservations})
}

func filterReservationsByDate(all []*reservation.Reservation, date time.Time) []*reservation.Reservation {
	var result []*reservation.Reservation
	targetDate := date.Truncate(24 * time.Hour)
	for _, r := range all {
		if r.Date.Truncate(24 * time.Hour).Equal(targetDate) {
			result = append(result, r)
		}
	}
	return result
}
