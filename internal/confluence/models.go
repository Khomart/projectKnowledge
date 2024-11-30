package confluence

type SearchResult struct {
	Results []struct {
		ID     string `json:"id"`
		Type   string `json:"type"`
		Status string `json:"status"`
		Title  string `json:"title"`
		// Space    Space    `json:"space"`
		// History  History  `json:"history"`
		// Metadata Metadata `json:"metadata"`
		// Links    Links    `json:"_links"`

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

type History struct {
	LastUpdated struct {
		By struct {
			DisplayName string `json:"displayName"`
			Email       string `json:"email"`
		} `json:"by"`
		When string `json:"when"`
	} `json:"lastUpdated"`
}

type Metadata struct {
	Labels struct {
		Results []struct {
			Name string `json:"name"`
		} `json:"results"`
	} `json:"labels"`
}

type Links struct {
	WebUI string `json:"webui"`
	Self  string `json:"self"`
}

type ConfluencePage struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title"`
	Body  struct {
		Storage struct {
			Value          string `json:"value"`
			Representation string `json:"representation"`
		} `json:"storage"`
	} `json:"body"`
	Version struct {
		Number int `json:"number"`
	} `json:"version"`
	Links struct {
		WebUI string `json:"webui"`
	} `json:"_links"`
}
