// Copyright (C) 2026 2sip <https://github.com/2sip>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package nytapi

import (
	"encoding/xml"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetRSSFeed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Technology.xml" {
			t.Errorf("Expected path /Technology.xml, got %s", r.URL.Path)
		}

		response := `<?xml version="1.0" encoding="UTF-8"?>
<rss xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:media="http://search.yahoo.com/mrss/" xmlns:atom="http://www.w3.org/2005/Atom" xmlns:nyt="http://www.nytimes.com/namespaces/rss/2.0" version="2.0">
<channel>
	<title>NYT &gt; Technology</title>
	<link>https://www.nytimes.com/section/technology</link>
	<atom:link href="https://rss.nytimes.com/services/xml/rss/nyt/Technology.xml" rel="self" type="application/rss+xml" />
	<description>Technology news.</description>
	<language>en-us</language>
	<copyright>Copyright 2024 The New York Times Company</copyright>
	<lastBuildDate>Mon, 01 Jan 2024 00:00:00 GMT</lastBuildDate>
	<image>
		<title>NYT &gt; Technology</title>
		<url>https://static01.nyt.com/images/misc/NYT_logo_rss_250x40.png</url>
		<link>https://www.nytimes.com/section/technology</link>
	</image>
	<item>
		<title>Test Article Title</title>
		<link>https://www.nytimes.com/2024/01/01/technology/test-article.html</link>
		<guid isPermaLink="true">https://www.nytimes.com/2024/01/01/technology/test-article.html</guid>
		<atom:link href="https://www.nytimes.com/2024/01/01/technology/test-article.html" rel="standout" />
		<description>Test description.</description>
		<dc:creator>John Doe</dc:creator>
		<pubDate>Mon, 01 Jan 2024 00:00:00 GMT</pubDate>
		<category domain="http://www.nytimes.com/namespaces/keywords/nyt_geo">Technology</category>
		<media:content url="https://static01.nyt.com/images/2024/01/01/technology/01test/01test-moth.jpg" medium="image" height="151" width="151" />
		<media:description>Test image description</media:description>
		<media:credit>Photographer/NYT</media:credit>
	</item>
</channel>
</rss>`
		w.Header().Set("Content-Type", "application/xml")
		w.Write([]byte(response))
	}))
	defer server.Close()

	originalURL := RSSBaseURL
	RSSBaseURL = server.URL
	defer func() {
		RSSBaseURL = originalURL
	}()

	feed, err := GetRSSFeed("Technology")
	if err != nil {
		t.Fatalf("GetRSSFeed failed: %v", err)
	}

	if feed.Channel.Title != "NYT > Technology" {
		t.Errorf("Expected title 'NYT > Technology', got '%s'", feed.Channel.Title)
	}

	if len(feed.Channel.Items) != 1 {
		t.Fatalf("Expected 1 item, got %d", len(feed.Channel.Items))
	}

	item := feed.Channel.Items[0]
	if item.Title != "Test Article Title" {
		t.Errorf("Expected item title 'Test Article Title', got '%s'", item.Title)
	}

	// Check namespaced fields
	// If XML unmarshal fails for namespaced fields without explicit namespace handling in struct tags, these might be empty.
	if item.Creator != "John Doe" {
		t.Errorf("Expected creator 'John Doe', got '%s'", item.Creator)
	}

	if item.Media.URL != "https://static01.nyt.com/images/2024/01/01/technology/01test/01test-moth.jpg" {
		t.Errorf("Expected media URL, got '%s'", item.Media.URL)
	}
	// Test API Error
	t.Run("API Error", func(t *testing.T) {
		server500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Internal Server Error"))
		}))
		defer server500.Close()

		originalURL := RSSBaseURL
		RSSBaseURL = server500.URL
		defer func() {
			RSSBaseURL = originalURL
		}()

		_, err := GetRSSFeed("Technology")
		if err == nil {
			t.Error("Expected API error")
		} else {
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Errorf("Expected APIError, got %T: %v", err, err)
			} else if apiErr.StatusCode != 500 {
				t.Errorf("Expected status 500, got %d", apiErr.StatusCode)
			}
		}
	})

	// Test Network Error
	t.Run("Network Error", func(t *testing.T) {
		originalURL := RSSBaseURL
		RSSBaseURL = "http://invalid-url-that-does-not-exist"
		defer func() {
			RSSBaseURL = originalURL
		}()

		_, err := GetRSSFeed("Technology")
		if err == nil {
			t.Error("Expected network error")
		} else {
			var netErr *NetworkError
			if !errors.As(err, &netErr) {
				t.Errorf("Expected NetworkError, got %T: %v", err, err)
			}
		}
	})
}

func TestRSSFeedParsing(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<rss xmlns:dc="http://purl.org/dc/elements/1.1/" version="2.0">
<channel>
	<item>
		<dc:creator>Author Name</dc:creator>
	</item>
</channel>
</rss>`

	var feed RSSFeed
	err := xml.Unmarshal([]byte(xmlData), &feed)
	if err != nil {
		t.Fatalf("Failed to parse XML: %v", err)
	}

	if len(feed.Channel.Items) == 0 {
		t.Fatal("No items parsed")
	}

	if feed.Channel.Items[0].Creator != "Author Name" {
		t.Errorf("Expected creator 'Author Name', got '%s'", feed.Channel.Items[0].Creator)
	}
}

func TestGetRSSFeed_InvalidParams(t *testing.T) {
	// Empty section should default to "HomePage" and not return error
	feed, err := GetRSSFeed("")
	if err != nil {
		t.Errorf("Expected no error for empty section (should default to HomePage), got %v", err)
	} else if feed == nil {
		t.Error("Expected feed to be returned")
	}
}
