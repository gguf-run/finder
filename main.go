package main

/*
finder — Search Hugging Face Hub for GGUF model files.

Searches the Hugging Face Hub for GGUF format models and prints
download URLs.  By default output is plain text (one URL per line).
Use the -json flag to get structured JSON output.

Installation:
  go install github.com/gguf-run/finder@latest

As a library:
  import "github.com/gguf-run/finder/finder"

Flags:
  -q <query>      Search query (required).  Example: "llama", "deepseek coder"
  -limit <n>      Max models to return (default 20).
  -json           Output results as JSON instead of plain text.

Examples:
  finder -q llama
  finder -q "deepseek coder" -limit 50
  finder -q phi -json
*/

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/gguf-run/finder/finder"
)

type Output struct {
	Query   string         `json:"query"`
	Limit   int            `json:"limit"`
	Results []finder.Result `json:"results"`
}

func main() {
	searchQuery := flag.String("q", "", "search query")
	limit := flag.Int("limit", 20, "number of results")
	outputJSON := flag.Bool("json", false, "output as JSON")
	flag.Parse()

	if *searchQuery == "" {
		fmt.Fprintf(os.Stderr, "usage: finder -q <search-query> [-limit 20]\n")
		os.Exit(1)
	}

	results, err := finder.Search(context.Background(), *searchQuery, *limit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if *outputJSON {
		out := Output{
			Query:   *searchQuery,
			Limit:   *limit,
			Results: results,
		}
		json.NewEncoder(os.Stdout).Encode(out)
	} else {
		for _, r := range results {
			for _, f := range r.Files {
				fmt.Println(f)
			}
		}
	}
}
