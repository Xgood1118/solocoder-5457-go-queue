package handler

import (
	"restaurant-queue/internal/table"
	"restaurant-queue/internal/ticket"
)

func (h *Handler) onTicketCalled(t *ticket.Ticket, tbl *table.Table) {
	h.StatsManager.RecordTicketCreated(t)

	var tableInfo *table.Table
	if tbl != nil {
		tableInfo = tbl
	}

	payload := map[string]interface{}{
		"ticket": t.Snapshot(false),
		"type":   t.Type,
	}
	if tableInfo != nil {
		payload["table"] = map[string]interface{}{
			"id":       tableInfo.ID,
			"type":     tableInfo.Type,
			"size":     tableInfo.Size,
			"roomType": tableInfo.RoomType,
		}
	}

	h.Hub.Broadcast("call", payload)

	go h.SMSNotifier.SendCallNotify(t)
}

func (h *Handler) onTicketExpired(t *ticket.Ticket) {
	h.StatsManager.RecordTicketExpired(t)

	h.Hub.Broadcast("expire", map[string]interface{}{
		"ticket": t.Snapshot(false),
		"type":   t.Type,
	})

	go h.SMSNotifier.SendExpiredNotify(t)
}

func (h *Handler) onTicketSeated(t *ticket.Ticket) {
	h.StatsManager.RecordTicketSeated(t)

	h.Hub.Broadcast("seated", map[string]interface{}{
		"ticket": t.Snapshot(false),
		"type":   t.Type,
	})
}
