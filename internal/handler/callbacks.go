package handler

import (
	"time"

	"restaurant-queue/internal/config"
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

	h.seatedMu.Lock()
	defer h.seatedMu.Unlock()

	if existing, ok := h.seatedTickets[t.ID]; ok {
		existing.Stop()
	}

	h.seatedTickets[t.ID] = time.AfterFunc(config.AppConfig.RemindConfig.OrderRemindMinutes, func() {
		h.SMSNotifier.SendExpireWarn(t)
		h.Hub.Broadcast("order_remind", map[string]interface{}{
			"ticketId": t.ID,
			"number":   t.Number,
			"tableId":  t.TableID,
			"message":  "客人入座20分钟未点单，请催单",
		})
	})
}

func (h *Handler) cancelOrderRemind(ticketID string) {
	h.seatedMu.Lock()
	defer h.seatedMu.Unlock()

	if timer, ok := h.seatedTickets[ticketID]; ok {
		timer.Stop()
		delete(h.seatedTickets, ticketID)
	}
}
