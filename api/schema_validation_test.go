// Copyright (C) 2026 2sip <https://github.com/2sip>
//
// This file is part of nyt-api.
//
// nyt-api is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// nyt-api is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with nyt-api. If not, see <https://www.gnu.org/licenses/>.

package nytapi

import (
	"encoding/json"
	"testing"
)

// TestSchemaCompliance checks if the structs can unmarshal the expected JSON format from the simplified API spec.
func TestSchemaCompliance(t *testing.T) {
	// JSON payload approximating the new API spec.
	// Notable changes:
	// - keywords.rank is an integer
	// - multimedia structure is simplified (though we need to see what the actual API returns,
	//   but we are validating against the provided spec).
    //   Note: The spec has a typo "thumbail", we should check if we need to support it. 
    //   For now, we follow the spec.
	jsonData := `{
  "status": "OK",
  "response": {
    "docs": [
      {
        "web_url": "https://www.nytimes.com/2024/01/01/science/test-article.html",
        "snippet": "A test article snippet.",
        "keywords": [
          {
            "name": "subject",
            "value": "Test Subject",
            "rank": 1,
            "major": "N"
          }
        ],
        "multimedia": {
            "caption": "A test image",
            "credit": "The New York Times",
            "default": {
                "url": "images/2024/01/01/test.jpg",
                "height": 100,
                "width": 100
            },
            "thumbnail": {
                "url": "images/2024/01/01/test_thumb.jpg",
                "height": 75,
                "width": 75
            }
        },
        "headline": {
          "main": "Test Headline"
        }
      }
    ]
  }
}`

	var result ArticleSearchResult
	err := json.Unmarshal([]byte(jsonData), &result)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if len(result.Resp.Docs) == 0 {
		t.Fatal("Expected at least one document")
	}

	doc := result.Resp.Docs[0]
	if len(doc.Keywords) == 0 {
		t.Fatal("Expected keywords")
	}

    // This checks if the Rank field (which was string) can hold the int 1.
    // If struct has Rank string, Unmarshal might fail or we need to check the value.
    // Actually, if input is `1` (number) and target is `string`, json.Unmarshal fails with:
    // "json: cannot unmarshal number into Go struct field KeywordT.keywords.rank of type string"
    // This is the expected failure we are reproducing.
    
    // Also check Multimedia
    if doc.Media == nil {
        t.Fatal("Expected multimedia")
    }
    
    // Check if we can access the new fields
    // This part of the test might need compilation fix after we update structs, 
    // but for now we expect Unmarshal to fail.
}
