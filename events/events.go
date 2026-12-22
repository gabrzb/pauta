// Package events holds what the application tells browsers in real time.
// Payloads carry IDs only: the browser reloads what changed through the
// routes that check access, so a broadcast never leaks a message's body.
package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

// What changed in a conversation.
const (
	MessageSent    = "sent"
	MessageEdited  = "edited"
	MessageDeleted = "deleted"
	MessageReacted = "reacted"
	MessagePinned  = "pinned"
)

// ConversationChanged tells whoever has the conversation open that its
// messages changed.
type ConversationChanged struct {
	ConversationID int64  `json:"conversationId,string"`
	MessageID      int64  `json:"messageId,string"`
	ParentID       int64  `json:"parentId,string,omitempty"`
	What           string `json:"what"`
	// ClientID lets the sender's other tabs tell their own message apart.
	ClientID string `json:"clientId,omitempty"`
}

func (e ConversationChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("conversations.%d", e.ConversationID))}
}

// InboxChanged tells people their sidebar changed: a new message counts as
// unread, a new conversation appeared, or someone mentioned them.
type InboxChanged struct {
	UserIDs        []int64 `json:"-"`
	ConversationID int64   `json:"conversationId,string"`
	// Mentioned is who the message mentions, among UserIDs.
	Mentioned []string `json:"mentioned"`
	// Joined tells that UserIDs were just added to the channel, with no new message.
	Joined bool `json:"joined,omitempty"`
	// Workspace is the slug of the new message's workspace, which may not be the open one.
	Workspace string `json:"workspace,omitempty"`
}

func (e InboxChanged) BroadcastOn() []broadcast.Channel {
	channels := make([]broadcast.Channel, len(e.UserIDs))
	for i, id := range e.UserIDs {
		channels[i] = broadcast.Private(fmt.Sprintf("users.%d", id))
	}

	return channels
}

// AccessRevoked logs a removed or blocked person out of every open tab.
type AccessRevoked struct {
	UserID int64 `json:"-"`
}

func (e AccessRevoked) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.UserID))}
}

// MemberChanged tells the workspace that someone's name, title or status changed.
type MemberChanged struct {
	Workspace string `json:"-"`
	UserID    int64  `json:"userId,string"`
}

func (e MemberChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Presence("workspaces." + e.Workspace)}
}
