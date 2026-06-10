package sms

import (
	"log"
	"restaurant-queue/internal/ticket"
)

type Notifier interface {
	SendCallNotify(t *ticket.Ticket) error
	SendExpireWarn(t *ticket.Ticket) error
	SendExpiredNotify(t *ticket.Ticket) error
}

type LogNotifier struct{}

func NewLogNotifier() *LogNotifier {
	return &LogNotifier{}
}

func (n *LogNotifier) SendCallNotify(t *ticket.Ticket) error {
	log.Printf("[SMS MOCK] 发送叫号通知到 %s: 您的号码 %s 已叫号，请尽快到店入座", t.Phone, t.Number)
	return nil
}

func (n *LogNotifier) SendExpireWarn(t *ticket.Ticket) error {
	log.Printf("[SMS MOCK] 发送过号预警到 %s: 您的号码 %s 即将过号，请尽快到店", t.Phone, t.Number)
	return nil
}

func (n *LogNotifier) SendExpiredNotify(t *ticket.Ticket) error {
	log.Printf("[SMS MOCK] 发送过号通知到 %s: 您的号码 %s 已过号作废，请重新取号", t.Phone, t.Number)
	return nil
}
