package handler

import (
	"restaurant-queue/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(h *Handler) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.AuthMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	r.GET("/ws", func(c *gin.Context) {
		h.Hub.HandleWS(c.Writer, c.Request)
	})

	api := r.Group("/api")
	{
		tickets := api.Group("/tickets")
		{
			tickets.POST("", h.CreateTicket)
			tickets.GET("", h.ListTickets)
			tickets.GET("/:id", h.GetTicket)
			tickets.POST("/:id/cancel", h.CancelTicket)
			tickets.GET("/:id/history", h.GetTicketHistory)
			tickets.GET("/:id/position", h.GetPosition)
		}

		call := api.Group("/call")
		{
			call.GET("/next", h.CallNext)
			call.POST("/next", h.CallNext)
			call.POST("/:id/seat", h.ConfirmSeat)
			call.POST("/:id/complete", h.CompleteTicket)
			call.GET("/called", h.GetCalledTickets)
		}

		queue := api.Group("/queue")
		{
			queue.GET("/status", h.GetQueueStatus)
		}

		tables := api.Group("/tables")
		{
			tables.GET("", h.ListTables)
			tables.POST("", middleware.ManagerOnly(), h.AddTable)
			tables.GET("/:id", h.GetTable)
			tables.POST("/:id/release", h.ReleaseTable)
		}

		reservations := api.Group("/reservations")
		{
			reservations.POST("", h.CreateReservation)
			reservations.GET("", h.ListReservations)
			reservations.GET("/phone", h.FindReservationsByPhone)
			reservations.GET("/:id", h.GetReservation)
			reservations.POST("/checkin", h.CheckInReservation)
			reservations.POST("/:id/cancel", h.CancelReservation)
		}

		stats := api.Group("/stats")
		{
			stats.GET("/today", h.GetTodayStats)
			stats.GET("/date/:date", h.GetStatsByDate)
			stats.GET("/range", h.GetStatsRange)
			stats.GET("/vip-report", middleware.ManagerOnly(), h.GetVIPReport)
		}
	}

	return r
}
