package protocol

import "time"

type Message struct {
	IntentID  string                 `json:"intentId"`
	Source    string                 `json:"source"` // editor | browser
	Type      string                 `json:"type"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp time.Time              `json:"timestamp"`
}
