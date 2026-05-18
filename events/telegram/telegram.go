package telegram

import (
	"bot-read-adviser/clients/telegram"
	"bot-read-adviser/events"
	"bot-read-adviser/lib/e"
	"bot-read-adviser/storage"
	"errors"
)

var ErrUnknownEventType = errors.New("unknown event type")
var ErrUnknownMetaType = errors.New("unknown meta type in event")

type Meta struct {
	ChatID   int
	UserName string
}

type TelegramProcessor struct {
	client  *telegram.Client
	offset  int
	storage storage.IStorage
}

func New(client *telegram.Client, storage storage.IStorage) TelegramProcessor {
	return TelegramProcessor{
		client:  client,
		offset:  0,
		storage: storage,
	}
}

func (tp *TelegramProcessor) Fetch(limit int) ([]events.Event, error) {
	updates, err := tp.client.Updates(tp.offset, limit)
	if err != nil {
		return nil, e.Wrap("faleid get events", err)
	}

	if len(updates) == 0 {
		return nil, nil
	}

	res := make([]events.Event, 0, len(updates))

	for _, upd := range updates {
		res = append(res, createEvent(upd))
	}

	tp.offset = updates[len(updates)-1].ID + 1

	return res, nil
}

func (tp *TelegramProcessor) Process(event events.Event) error {
	switch event.Type {
	case events.Message:
		err := tp.processMessage(event)
		return err
	default:
		return ErrUnknownEventType
	}
}

func (tp *TelegramProcessor) processMessage(event events.Event) error {
	m, err := meta(event)
	if err != nil {
		return e.Wrap("failed processMessage", err)
	}

	err = tp.doCMD(event.Text, m.ChatID, m.UserName)
	if err != nil {
		return err
	}

	return nil
}

func meta(event events.Event) (Meta, error) {
	res, ok := event.Meta.(Meta)
	if !ok {
		return Meta{}, e.Wrap("failed meta", ErrUnknownMetaType)
	}
	return res, nil
}

func createEvent(upd telegram.Update) events.Event {
	updType := fetchType(upd)
	res := events.Event{
		Type: updType,
		Text: fetchText(upd),
	}

	if updType == events.Message {
		res.Meta = Meta{
			ChatID:   upd.Message.Chat.ID,
			UserName: upd.Message.From.Username,
		}
	}

	return res
}

func fetchText(upd telegram.Update) string {
	if upd.Message == nil {
		return ""
	}
	return upd.Message.Text
}

func fetchType(upd telegram.Update) events.Type {
	if upd.Message == nil {
		return events.Unknown
	}
	return events.Message
}
