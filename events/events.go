// Package events holds what the application tells browsers in real time.
// Payloads carry IDs only: the browser reloads what changed through the
// routes that check access, so a broadcast never leaks a message's body.
package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

const (
	MessageSent    = "sent"
	MessageEdited  = "edited"
	MessageDeleted = "deleted"
	MessageReacted = "reacted"
	MessagePinned  = "pinned"
)

type ConversationChanged struct {
	ConversationID int64  `json:"conversationId,string"`
	MessageID      int64  `json:"messageId,string"`
	ParentID       int64  `json:"parentId,string,omitempty"`
	What           string `json:"what"`
	ClientID       string `json:"clientId,omitempty"`
}

func (e ConversationChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("conversations.%d", e.ConversationID))}
}

type InboxChanged struct {
	UserIDs        []int64  `json:"-"`
	ConversationID int64    `json:"conversationId,string"`
	Mentioned      []string `json:"mentioned"`
	Direct         bool     `json:"direct,omitempty"`
	Muted          bool     `json:"muted,omitempty"`
	Joined         bool     `json:"joined,omitempty"`
	Opened         bool     `json:"opened,omitempty"`
	Workspace      string   `json:"workspace,omitempty"`
}

func (e InboxChanged) BroadcastOn() []broadcast.Channel {
	channels := make([]broadcast.Channel, len(e.UserIDs))
	for i, id := range e.UserIDs {
		channels[i] = broadcast.Private(fmt.Sprintf("users.%d", id))
	}

	return channels
}

type AccessRevoked struct {
	UserID int64 `json:"-"`
}

func (e AccessRevoked) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.UserID))}
}

// MemberChanged leaves UserID out when several people changed at once.
type MemberChanged struct {
	Workspace string `json:"-"`
	UserID    int64  `json:"userId,string,omitempty"`
}

func (e MemberChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Presence("workspaces." + e.Workspace)}
}
