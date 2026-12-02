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

// Payload 给前端一屏消息：每条都给完整内容。
func (s *MessageService) Payload() (core.MessagesPayload, error) {
	return s.PayloadSince(0)
}

// PayloadSince 只给「最近一次活动」晚于 since（Unix 毫秒）的消息：since = 0 就是全部。
// 未读的规则只写在这一处，前端把上次读到的时刻存下来，用这个接口问数量。
func (s *MessageService) PayloadSince(since int64) (core.MessagesPayload, error) {
	messages, err := s.store.List()
	if err != nil {
		return core.MessagesPayload{}, err
	}
	views := make([]core.MessageView, 0, len(messages))
	latest := int64(0)
	for index := range messages {
		activity := messages[index].Activity()
		if activity > latest {
			latest = activity
		}
		if activity <= since {
			continue
		}
		views = append(views, messages[index].View())
	}
	return core.MessagesPayload{
		Messages: views,
		Summary:  core.MessageSummary{Total: len(views), LatestAt: latest},
	}, nil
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
