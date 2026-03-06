// Package rag 提供会话记忆管理功能。
package rag

import (
	"sync"
	"time"
)

// Message 表示单条对话消息。
type Message struct {
	Role      string    // "user" 或 "assistant"
	Content   string    // 消息内容
	Timestamp time.Time // 时间戳
}

// ConversationMemory 会话记忆接口。
type ConversationMemory interface {
	// AddMessage 添加消息到会话
	AddMessage(conversationID string, msg Message)

	// GetHistory 获取会话历史
	GetHistory(conversationID string) []Message

	// Clear 清空会话历史
	Clear(conversationID string)
}

// InMemoryConversationMemory 基于内存的会话记忆实现。
type InMemoryConversationMemory struct {
	mu      sync.RWMutex
	storage map[string][]Message
}

// NewInMemoryConversationMemory 创建内存会话记忆实例。
func NewInMemoryConversationMemory() *InMemoryConversationMemory {
	return &InMemoryConversationMemory{
		storage: make(map[string][]Message),
	}
}

// AddMessage 添加消息到会话。
func (m *InMemoryConversationMemory) AddMessage(conversationID string, msg Message) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}

	m.storage[conversationID] = append(m.storage[conversationID], msg)
}

// GetHistory 获取会话历史。
func (m *InMemoryConversationMemory) GetHistory(conversationID string) []Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	history := m.storage[conversationID]
	if history == nil {
		return []Message{}
	}

	// 返回副本避免外部修改
	result := make([]Message, len(history))
	copy(result, history)
	return result
}

// Clear 清空会话历史。
func (m *InMemoryConversationMemory) Clear(conversationID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.storage, conversationID)
}
