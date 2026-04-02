package domain

import "time"

type ThreadId string
type ProjectId string
type CommandId string
type EventId string
type MessageId string
type TurnId string

type ModelSelection string
type RuntimeMode string
type ProviderInteractionMode string

type ProjectScript struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

type OrchestrationProject struct {
	ID                    ProjectId       `json:"id"`
	Title                 string          `json:"title"`
	WorkspaceRoot         string          `json:"workspaceRoot"`
	DefaultModelSelection *ModelSelection `json:"defaultModelSelection"`
	Scripts               []ProjectScript `json:"scripts"`
	CreatedAt             string          `json:"createdAt"`
	UpdatedAt             string          `json:"updatedAt"`
	DeletedAt             *string         `json:"deletedAt"`
}

type OrchestrationMessageRole string

type OrchestrationMessage struct {
	ID        MessageId                `json:"id"`
	Role      OrchestrationMessageRole `json:"role"`
	Text      string                   `json:"text"`
	TurnId    *TurnId                  `json:"turnId"`
	Streaming bool                     `json:"streaming"`
	CreatedAt string                   `json:"createdAt"`
	UpdatedAt string                   `json:"updatedAt"`
}

type OrchestrationThread struct {
	ID              ThreadId                `json:"id"`
	ProjectID       ProjectId               `json:"projectId"`
	Title           string                  `json:"title"`
	ModelSelection  ModelSelection          `json:"modelSelection"`
	RuntimeMode     RuntimeMode             `json:"runtimeMode"`
	InteractionMode ProviderInteractionMode `json:"interactionMode"`
	Branch          *string                 `json:"branch"`
	WorktreePath    *string                 `json:"worktreePath"`
	Messages        []OrchestrationMessage  `json:"messages"`
	CreatedAt       string                  `json:"createdAt"`
	UpdatedAt       string                  `json:"updatedAt"`
	ArchivedAt      *string                 `json:"archivedAt"`
	DeletedAt       *string                 `json:"deletedAt"`
}

type OrchestrationReadModel struct {
	SnapshotSequence int                    `json:"snapshotSequence"`
	Projects         []OrchestrationProject `json:"projects"`
	Threads          []OrchestrationThread  `json:"threads"`
	UpdatedAt        string                 `json:"updatedAt"`
}

type OrchestrationEventType string

const (
	EventTypeProjectCreated     OrchestrationEventType = "project.created"
	EventTypeProjectMetaUpdated OrchestrationEventType = "project.meta-updated"
	EventTypeProjectDeleted     OrchestrationEventType = "project.deleted"
	EventTypeThreadCreated      OrchestrationEventType = "thread.created"
	EventTypeThreadMessageSent  OrchestrationEventType = "thread.message-sent"
)

type OrchestrationEventMetadata struct {
	Timestamp time.Time `json:"timestamp"`
}

type OrchestrationEvent struct {
	Type             OrchestrationEventType     `json:"type"`
	EventId          EventId                    `json:"eventId"`
	CausationEventId *EventId                   `json:"causationEventId"`
	Metadata         OrchestrationEventMetadata `json:"metadata"`
	ProjectId        ProjectId                  `json:"projectId"`
	ThreadId         ThreadId                   `json:"threadId"`
	Message          *OrchestrationMessage      `json:"message,omitempty"`
}

type ClientThreadTurnStartCommandMessage struct {
	MessageId   MessageId     `json:"messageId"`
	Role        string        `json:"role"`
	Text        string        `json:"text"`
	Attachments []interface{} `json:"attachments"`
}

type ClientThreadTurnStartCommand struct {
	Type           string                              `json:"type"`
	CommandId      CommandId                           `json:"commandId"`
	ThreadId       ThreadId                            `json:"threadId"`
	Message        ClientThreadTurnStartCommandMessage `json:"message"`
	ModelSelection *ModelSelection                     `json:"modelSelection,omitempty"`
}
