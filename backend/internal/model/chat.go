package model

import "time"

const (
	ChatTypeCryptoAnalysis = "crypto_analysis"
)

// ChatMessage 保存 AI 对话/分析记录，当前用于 K 线分析历史
type ChatMessage struct {
	ID         uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID     uint64    `json:"userId" gorm:"not null;index:idx_chat_messages_user_id"`
	ChatType   string    `json:"chatType" gorm:"size:32;not null;index:idx_chat_messages_parent,priority:1;uniqueIndex:uk_chat_messages_parent_seq,priority:1"`
	ParentID   uint64    `json:"parentId" gorm:"not null;index:idx_chat_messages_parent,priority:2;uniqueIndex:uk_chat_messages_parent_seq,priority:2"`
	Role       string    `json:"role" gorm:"size:32;not null"`
	Content    string    `json:"content" gorm:"type:text;not null"`
	Sequence   int       `json:"sequence" gorm:"not null;uniqueIndex:uk_chat_messages_parent_seq,priority:3"`
	TokenUsage *int      `json:"tokenUsage,omitempty" gorm:"size:11"`
	CreatedAt  time.Time `json:"createdAt" gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (ChatMessage) TableName() string { return "chat_messages" }
