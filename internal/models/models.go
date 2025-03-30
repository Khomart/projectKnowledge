package models

const (
	SourceTypeConfluence SourceType = "confluence"
	SourceTypeJira       SourceType = "jira"
	SourceTypeSlack      SourceType = "slack"
	SourceTypeZoom       SourceType = "zoom"
)

type SourceType string

type DataUpdate struct {
	ID   string     `json:"messageId"`
	Body string     `json:"body"`
	Type SourceType `json:"type"`
}
