package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type contextKey string

const usernameKey contextKey = "username"

type apiClient struct {
	base string
	http *http.Client
}

func (c *apiClient) do(ctx context.Context, method, path string, body any) ([]byte, error) {
	username, _ := ctx.Value(usernameKey).(string)
	if username == "" {
		return nil, fmt.Errorf("missing z-user-name: set the z-user-name header on the MCP request")
	}
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("z-user-name", username)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

func textResult(data []byte) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
	}, nil, nil
}

func errResult(err error) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
	}, nil, nil
}

type CreateDeckArgs struct {
	Name        string `json:"name" jsonschema:"the deck name"`
	Description string `json:"description" jsonschema:"a short description of the deck"`
}

type GetDeckArgs struct {
	ID uint `json:"id" jsonschema:"deck ID"`
}

type UpdateDeckArgs struct {
	ID          uint   `json:"id" jsonschema:"deck ID"`
	Name        string `json:"name" jsonschema:"new deck name"`
	Description string `json:"description" jsonschema:"new deck description"`
}

type CreateCardArgs struct {
	DeckID uint   `json:"deck_id" jsonschema:"ID of the deck this card belongs to"`
	Front  string `json:"front" jsonschema:"front side of the card (question/prompt)"`
	Back   string `json:"back" jsonschema:"back side of the card (answer)"`
}

type GetCardArgs struct {
	ID uint `json:"id" jsonschema:"card ID"`
}

type UpdateCardArgs struct {
	ID     uint   `json:"id" jsonschema:"card ID"`
	DeckID uint   `json:"deck_id" jsonschema:"ID of the deck this card belongs to"`
	Front  string `json:"front" jsonschema:"front side of the card (question/prompt)"`
	Back   string `json:"back" jsonschema:"back side of the card (answer)"`
}

type DeleteCardArgs struct {
	ID uint `json:"id" jsonschema:"card ID"`
}

func main() {
	apiBase := os.Getenv("API_BASE_URL")
	if apiBase == "" {
		apiBase = "http://localhost:8082"
	}

	c := &apiClient{
		base: apiBase,
		http: &http.Client{},
	}

	server := mcp.NewServer(
		&mcp.Implementation{Name: "oboe-mcp", Version: "1.0.0"},
		&mcp.ServerOptions{
			Instructions: `You have access to a flashcard (lian-flashcards) API.
Use these tools whenever the user asks to create, view, update, or delete flashcard decks or cards.

- create_deck / list_decks / get_deck / update_deck: manage decks (collections of cards)
- create_card / list_cards / get_card / update_card / delete_card: manage individual cards inside a deck

A card has a "front" (question/prompt) and a "back" (answer). Always associate a card with a deck via deck_id.`,
		},
	)

	// Deck tools

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_deck",
		Description: "Create a new flashcard deck",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateDeckArgs) (*mcp.CallToolResult, any, error) {
		data, err := c.do(ctx, "POST", "/api/v1/decks", args)
		if err != nil {
			return errResult(err)
		}
		return textResult(data)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_decks",
		Description: "List all flashcard decks",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args struct{}) (*mcp.CallToolResult, any, error) {
		data, err := c.do(ctx, "GET", "/api/v1/decks", nil)
		if err != nil {
			return errResult(err)
		}
		return textResult(data)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_deck",
		Description: "Get a flashcard deck by ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetDeckArgs) (*mcp.CallToolResult, any, error) {
		data, err := c.do(ctx, "GET", fmt.Sprintf("/api/v1/decks/%d", args.ID), nil)
		if err != nil {
			return errResult(err)
		}
		return textResult(data)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_deck",
		Description: "Update an existing flashcard deck",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args UpdateDeckArgs) (*mcp.CallToolResult, any, error) {
		body := map[string]any{"name": args.Name, "description": args.Description}
		data, err := c.do(ctx, "PUT", fmt.Sprintf("/api/v1/decks/%d", args.ID), body)
		if err != nil {
			return errResult(err)
		}
		return textResult(data)
	})

	// Card tools

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_card",
		Description: "Create a new flashcard in a deck",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateCardArgs) (*mcp.CallToolResult, any, error) {
		data, err := c.do(ctx, "POST", "/api/v1/cards", args)
		if err != nil {
			return errResult(err)
		}
		return textResult(data)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_cards",
		Description: "List all flashcards",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args struct{}) (*mcp.CallToolResult, any, error) {
		data, err := c.do(ctx, "GET", "/api/v1/cards", nil)
		if err != nil {
			return errResult(err)
		}
		return textResult(data)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_card",
		Description: "Get a flashcard by ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args GetCardArgs) (*mcp.CallToolResult, any, error) {
		data, err := c.do(ctx, "GET", fmt.Sprintf("/api/v1/cards/%d", args.ID), nil)
		if err != nil {
			return errResult(err)
		}
		return textResult(data)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_card",
		Description: "Update an existing flashcard",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args UpdateCardArgs) (*mcp.CallToolResult, any, error) {
		body := map[string]any{"deck_id": args.DeckID, "front": args.Front, "back": args.Back}
		data, err := c.do(ctx, "PUT", fmt.Sprintf("/api/v1/cards/%d", args.ID), body)
		if err != nil {
			return errResult(err)
		}
		return textResult(data)
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_card",
		Description: "Delete a flashcard by ID",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args DeleteCardArgs) (*mcp.CallToolResult, any, error) {
		_, err := c.do(ctx, "DELETE", fmt.Sprintf("/api/v1/cards/%d", args.ID), nil)
		if err != nil {
			return errResult(err)
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "card deleted"}},
		}, nil, nil
	})

	port := "8081"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	httpHandler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		username := r.Header.Get("z-user-name")
		if username != "" {
			ctx := context.WithValue(r.Context(), usernameKey, username)
			*r = *r.WithContext(ctx)
		}
		return server
	}, nil)

	http.Handle("/mcp", httpHandler)
	log.Printf("MCP server listening on :%s/mcp", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
