// Package finder provides functions to search Hugging Face Hub for GGUF model files.
package finder

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Model represents a raw model response from the Hugging Face API.
type Model struct {
	ID       string    `json:"id"`
	ModelID  string    `json:"modelId"`
	Siblings []Sibling `json:"siblings"`
}

// Sibling represents a file within a model repository.
type Sibling struct {
	RFilename string `json:"rfilename"`
}

// Result holds a model and its matching GGUF file download URLs.
type Result struct {
	ModelID   string   `json:"modelId"`
	ModelName string   `json:"modelName"`
	Files     []string `json:"files"`
}

// Search queries the Hugging Face API for GGUF models matching the given query.
// Results are sorted by download count (descending).
func Search(ctx context.Context, query string, limit int) ([]Result, error) {
	apiURL := fmt.Sprintf(
		"https://huggingface.co/api/models?library=gguf&search=%s&sort=downloads&direction=-1&limit=%d&full=true",
		url.QueryEscape(query),
		limit,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("finder: creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("finder: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("finder: %s — %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var models []Model
	if err := json.NewDecoder(resp.Body).Decode(&models); err != nil {
		return nil, fmt.Errorf("finder: decoding response: %w", err)
	}

	var results []Result

	for _, model := range models {
		modelID := model.ModelID
		if modelID == "" {
			modelID = model.ID
		}

		var files []string
		for _, file := range model.Siblings {
			if strings.HasSuffix(strings.ToLower(file.RFilename), ".gguf") {
				files = append(files, fmt.Sprintf("https://huggingface.co/%s/resolve/main/%s", modelID, file.RFilename))
			}
		}

		if len(files) > 0 {
			results = append(results, Result{
				ModelID:   modelID,
				ModelName: modelID,
				Files:     files,
			})
		}
	}

	return results, nil
}
