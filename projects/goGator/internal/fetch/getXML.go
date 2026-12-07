package xmlFetch

import (
	"net/http"
	"encoding/xml"
	"context"
	"fmt"
	"io"
	"time"
)

func FeedFetch(ctx context.Context, feedURL string) (*RSSFeed, error) {
	client := http.Client{Timeout: 5 * time.Second}

	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("could not create request: %v", err)
	}

	req.Header.Set("User-Agent", "gator")

	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Could not complete request: %v", err)
	}

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("Could not process request: %v", err)
	}

	xmlData := RSSFeed{}
	err = xml.Unmarshal(dat, &xmlData)
	if err != nil {
		return nil, fmt.Errorf("Could not unmarshal request: %v", err)
	}

	return &xmlData, nil
}
