package confluence

import "time"

// ConfluenceSearchResultItem represents a single result from a Confluence search.
type ConfluenceSearchResultItem struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Status string `json:"status"`
	Title  string `json:"title"`
}

type SearchResult struct {
	Results   []ConfluenceSearchResultItem `json:"results"`
	Start     int                          `json:"start"`
	Limit     int                          `json:"limit"`
	Size      int                          `json:"size"`
	TotalSize int                          `json:"totalSize"`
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
	ID                  string                 `json:"id"`
	Type                string                 `json:"type"`
	Status              string                 `json:"status"`
	Title               string                 `json:"title"`
	MacroRenderedOutput map[string]interface{} `json:"macroRenderedOutput"`
	Body                struct {
		Storage struct {
			Value           string            `json:"value"`
			Representation  string            `json:"representation"`
			EmbeddedContent []interface{}     `json:"embeddedContent"`
			Expandable      map[string]string `json:"_expandable"`
		} `json:"storage"`
		Expandable map[string]string `json:"_expandable"`
	} `json:"body"`
	Extensions struct {
		Position int `json:"position"`
	} `json:"extensions"`
	Expandable map[string]string `json:"_expandable"`
	Links      Links             `json:"_links"`
}
