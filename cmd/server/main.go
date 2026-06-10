package main

import (
	"log"

	"restaurant-queue/internal/call"
	"restaurant-queue/internal/config"
	"restaurant-queue/internal/handler"
	"restaurant-queue/internal/queue"
	"restaurant-queue/internal/reservation"
	"restaurant-queue/internal/sms"
	"restaurant-queue/internal/stats"
	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"
	ws "restaurant-queue/internal/websocket"
)

func main() {
	cfg := config.Load()

	hub := ws.NewHub()
	go hub.Run()

	tableMgr := table.NewManager()
	ticketMgr := ticket.NewManager()
	queueMgr := queue.NewManager(tableMgr, ticketMgr)
	callMgr := call.NewManager(queueMgr, tableMgr, ticketMgr)
	reservationMgr := reservation.NewManager()
	statsMgr := stats.NewManager()
	smsNotifier := sms.NewLogNotifier()

	h := handler.NewHandler(
		ticketMgr,
		tableMgr,
		queueMgr,
		callMgr,
		reservationMgr,
		statsMgr,
		smsNotifier,
		hub,
	)

	initDemoData(tableMgr)

	r := handler.SetupRouter(h)

	log.Printf("Server starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initDemoData(tableMgr *table.Manager) {
	dineInSizes := []struct {
		size  table.TableSize
		count int
	}{
		{table.Size2, 5},
		{table.Size4, 8},
		{table.Size6, 4},
		{table.Size8, 2},
	}

	for _, s := range dineInSizes {
		for i := 1; i <= s.count; i++ {
			id := table.GenerateTableID(i, table.TypeDineIn, s.size, "")
			tbl := &table.Table{
				ID:     id,
				Type:   table.TypeDineIn,
				Size:   s.size,
				Status: table.StatusIdle,
			}
			tableMgr.AddTable(tbl)
		}
	}

	roomTypes := []struct {
		roomType table.RoomType
		count    int
	}{
		{table.RoomSmall, 3},
		{table.RoomMedium, 4},
		{table.RoomLarge, 2},
	}

	for _, rt := range roomTypes {
		for i := 1; i <= rt.count; i++ {
			id := table.GenerateTableID(i, table.TypeRoom, "", rt.roomType)
			tbl := &table.Table{
				ID:       id,
				Type:     table.TypeRoom,
				RoomType: rt.roomType,
				Status:   table.StatusIdle,
			}
			tableMgr.AddTable(tbl)
		}
	}

	log.Println("Demo data initialized")
}
