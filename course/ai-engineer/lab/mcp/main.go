// MCP lab: a local client starts a separate, read-only archive server.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type card struct{ Slug, Lang, Title, Body string }
type query struct {
	Term string `json:"term" jsonschema:"word to find in a card title"`
}
type matches struct {
	URIs []string `json:"uris"`
}

func archive(role string) (*mcp.Server, error) {
	if role != "reader" && role != "editor" {
		return nil, errors.New("unknown lab role")
	}
	data, err := os.ReadFile("../../archive.json")
	if err != nil {
		return nil, err
	}
	var cards []card
	if err = json.Unmarshal(data, &cards); err != nil {
		return nil, err
	}
	s := mcp.NewServer(&mcp.Implementation{Name: "archive", Version: "1"}, nil)
	var visible []card
	for _, c := range cards {
		if c.Lang != "en" || (c.Slug != "game-9" && !(role == "editor" && c.Slug == "game-6")) {
			continue
		}
		visible = append(visible, c)
		uri := "archive://games/" + c.Slug
		s.AddResource(&mcp.Resource{URI: uri, Name: c.Title, MIMEType: "text/plain"}, func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, Text: c.Body, MIMEType: "text/plain"}}}, nil
		})
	}
	mcp.AddTool(s, &mcp.Tool{Name: "archive_search", Description: "Find accessible English game titles"}, func(ctx context.Context, _ *mcp.CallToolRequest, q query) (*mcp.CallToolResult, matches, error) {
		result := matches{URIs: []string{}}
		term := strings.ToLower(strings.TrimSpace(q.Term))
		if term == "" {
			return nil, result, errors.New("empty search term")
		}
		// A fixed delay makes the deadline experiment reproducible.
		select {
		case <-ctx.Done():
			return nil, result, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
		for _, c := range visible {
			if strings.Contains(strings.ToLower(c.Title), term) {
				result.URIs = append(result.URIs, "archive://games/"+c.Slug)
			}
		}
		return nil, result, nil
	})
	return s, nil
}

func run() error {
	role := flag.String("role", "reader", "local fixture: reader or editor")
	timeout := flag.Duration("timeout", 2*time.Second, "operation deadline after initialization")
	flag.Parse()
	ctx := context.Background()
	if flag.Arg(0) == "serve" {
		s, err := archive(*role)
		if err != nil {
			return err
		}
		return s.Run(ctx, &mcp.StdioTransport{})
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	transport := &mcp.CommandTransport{Command: exec.Command(executable, "-role", *role, "serve")}
	client := mcp.NewClient(&mcp.Implementation{Name: "reader", Version: "1"}, nil)
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return err
	}
	defer session.Close()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	switch flag.Arg(0) {
	case "caps":
		info := session.InitializeResult()
		fmt.Printf("protocol=%s resources=%t tools=%t\n", info.ProtocolVersion, info.Capabilities.Resources != nil, info.Capabilities.Tools != nil)
	case "list":
		r, err := session.ListResources(ctx, nil)
		if err != nil {
			return err
		}
		for _, c := range r.Resources {
			fmt.Println(c.URI)
		}
	case "read":
		r, err := session.ReadResource(ctx, &mcp.ReadResourceParams{URI: flag.Arg(1)})
		if err != nil {
			return err
		}
		for _, c := range r.Contents {
			fmt.Println(c.Text)
		}
	case "search":
		r, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "archive_search", Arguments: query{Term: flag.Arg(1)}})
		if err != nil {
			return err
		}
		if r.IsError {
			return fmt.Errorf("tool failed: %v", r.Content)
		}
		return json.NewEncoder(os.Stdout).Encode(r.StructuredContent)
	default:
		return errors.New("choose caps, list, read or search")
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
