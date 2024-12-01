package confluence

import "time"

type SearchResult struct {
	Results []struct {
		ID     string `json:"id"`
		Type   string `json:"type"`
		Status string `json:"status"`
		Title  string `json:"title"`
	} `json:"results"`
	Start     int `json:"start"`
	Limit     int `json:"limit"`
	Size      int `json:"size"`
	TotalSize int `json:"totalSize"`
}

type Space struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type Version struct {
	Number    int       `json:"number"`
	Message   string    `json:"message"`
	MinorEdit bool      `json:"minorEdit"`
	AuthorID  string    `json:"authorId"`
	CreatedAt time.Time `json:"createdAt"`
}

type Links struct {
	EditUI   string `json:"editui"`
	WebUI    string `json:"webui"`
	EditUIV2 string `json:"edituiv2"`
	TinyUI   string `json:"tinyui"`
	Base     string `json:"base"`
}

type ConfluencePage struct {
	ParentType  string                 `json:"parentType"`
	OwnerID     string                 `json:"ownerId"`
	LastOwnerID *string                `json:"lastOwnerId"` // Nullable fields should use a pointer
	CreatedAt   time.Time              `json:"createdAt"`
	AuthorID    string                 `json:"authorId"`
	Position    int                    `json:"position"`
	Version     Version                `json:"version"`
	Title       string                 `json:"title"`
	Status      string                 `json:"status"`
	Body        map[string]interface{} `json:"body"` // Use a map for a flexible JSON object
	ParentID    string                 `json:"parentId"`
	SpaceID     string                 `json:"spaceId"`
	ID          string                 `json:"id"`
	Links       Links                  `json:"_links"`
}
