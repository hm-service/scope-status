package app

import (
	"time"

	"github.com/hm-service/scope-status/core"
	"github.com/hm-service/scope-status/store"
)

// MessageService 是消息的用例层：读写存储，并在变更后推一帧给订阅者。
type MessageService struct {
	store   *store.MessageStore
	monitor *Monitor
}

func NewMessageService(messages *store.MessageStore, monitor *Monitor) *MessageService {
	return &MessageService{store: messages, monitor: monitor}
}

func (s *MessageService) Store() *store.MessageStore { return s.store }

// Payload 给前端一屏公告：每条都给完整内容。
func (s *MessageService) Payload() (core.MessagesPayload, error) {
	messages, err := s.store.List()
	if err != nil {
		return core.MessagesPayload{}, err
	}
	views := make([]core.MessageView, 0, len(messages))
	for index := range messages {
		views = append(views, messages[index].View())
	}
	return core.MessagesPayload{Messages: views}, nil
}

func (s *MessageService) Create(title, text string, refs []store.AttachmentRef) (*core.Message, error) {
	return s.store.Create(title, text, refs, time.Now())
}

func (s *MessageService) Update(id string, title, text *string, refs []store.AttachmentRef, replaceAttachments bool) (*core.Message, error) {
	return s.store.Update(id, title, text, refs, replaceAttachments, time.Now().UnixMilli())
}

func (s *MessageService) Delete(id string) ([]string, error) {
	return s.store.Delete(id)
}

func (s *MessageService) Get(id string) (*core.Message, error) { return s.store.Get(id) }

func (s *MessageService) Stats() (store.MessageStats, error) { return s.store.Stats() }
