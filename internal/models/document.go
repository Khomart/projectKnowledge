package models

import "time"

type Document struct {
	ID     string `json:"_id"`
	Source struct {
		Content   string      `json:"content"`
		Vector    []float32   `json:"vector"`
		Metadata  interface{} `json:"metadata"`
		Timestamp time.Time   `json:"timestamp"`
	} `json:"_source"`
}

type DocumentVector struct {
	ID       string      `json:"_id"`
	Content  string      `json:"content"`
	Score    float32     `json:"_score"`
	Metadata interface{} `json:"metadata"`
}

type GapAnalysis struct {
	MissingTopics []string `json:"missing_topics"`
	Questions     []string `json:"questions"`
}

type OpenSearchEntry struct {
	Content     string       `json:"content"`
	Vector      []float32    `json:"vector"`
	Metadata    interface{}  `json:"metadata"`
	Timestamp   time.Time    `json:"timestamp"`
	GapAnalysis *GapAnalysis `json:"gap_analysis,omitempty"`
}

type EmbeddingInsertion struct {
	DocumentID string `json:"documentId"`
}
