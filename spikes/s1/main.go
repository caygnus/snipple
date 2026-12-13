package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const gateway = "https://ai-gateway.vercel.sh"

var understandSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"title":            map[string]any{"type": "string"},
		"summary":          map[string]any{"type": "string"},
		"summary_original": map[string]any{"type": "string"},
		"key_points":       map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"tags":             map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"language":         map[string]any{"type": "string"},
		"content_type":     map[string]any{"type": "string"},
		"ocr_text":         map[string]any{"type": "string"},
		"structured":       map[string]any{"type": "object", "additionalProperties": true},
	},
	"required":             []string{"title", "summary", "summary_original", "key_points", "tags", "language", "content_type", "ocr_text", "structured"},
	"additionalProperties": false,
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		must(fmt.Errorf("usage: s1 understand <model> <caption> <transcript> <jpg>... | embed | transcribe <audio> | serve"))
	}
	switch args[0] {
	case "understand":
		understand(args[1], args[2], args[3], args[4:])
	case "embed":
		post("/v1/embeddings", nil, map[string]any{"model": "voyage/voyage-4", "input": []string{"a reel about making masala chai"}, "input_type": "document", "dimensions": 1024})
	case "transcribe":
		audio, err := os.ReadFile(args[1])
		must(err)
		post("/v4/ai/transcription-model", map[string]string{"ai-model-id": "openai/gpt-transcribe", "ai-transcription-model-specification-version": "4"},
			map[string]any{"audio": base64.StdEncoding.EncodeToString(audio), "mediaType": "audio/mpeg"})
	case "serve":
		serve()
	}
}

func understand(model, caption, transcript string, frames []string) {
	client := anthropic.NewClient(option.WithBaseURL(gateway), option.WithAPIKey(os.Getenv("AI_GATEWAY_API_KEY")))
	blocks := []anthropic.ContentBlockParamUnion{}
	for _, f := range frames {
		b, err := os.ReadFile(f)
		must(err)
		blocks = append(blocks, anthropic.NewImageBlockBase64("image/jpeg", base64.StdEncoding.EncodeToString(b)))
	}
	blocks = append(blocks, anthropic.NewTextBlock("Caption: "+caption+"\nTranscript: "+transcript+"\nUnderstand this saved post."))
	msg, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: 2048,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(blocks...)},
		OutputConfig: anthropic.OutputConfigParam{
			Format: anthropic.JSONOutputFormatParam{Schema: understandSchema},
		},
	})
	must(err)
	fmt.Println("stop_reason:", msg.StopReason, "(refusal:", msg.StopReason == anthropic.StopReasonRefusal, ")")
	fmt.Println(msg.RawJSON())
}

func post(path string, headers map[string]string, body any) {
	b, err := json.Marshal(body)
	must(err)
	req, err := http.NewRequest(http.MethodPost, gateway+path, bytes.NewReader(b))
	must(err)
	req.Header.Set("Authorization", "Bearer "+os.Getenv("AI_GATEWAY_API_KEY"))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	must(err)
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	fmt.Println(res.Status)
	fmt.Println(string(out))
}

type echoIn struct {
	Text string `json:"text"`
}
type echoOut struct {
	Echo string `json:"echo"`
}

func serve() {
	supabase := strings.TrimRight(os.Getenv("SUPABASE_URL"), "/")
	keys, err := jwk.Fetch(context.Background(), supabase+"/auth/v1/.well-known/jwks.json")
	must(err)

	srv := mcp.NewServer(&mcp.Implementation{Name: "s1-echo", Version: "0"}, nil)
	mcp.AddTool(srv, &mcp.Tool{Name: "echo", Description: "Echo the text back"},
		func(_ context.Context, _ *mcp.CallToolRequest, in echoIn) (*mcp.CallToolResult, echoOut, error) {
			return nil, echoOut{Echo: in.Text}, nil
		})
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		tok, err := jwt.ParseString(raw, jwt.WithKeySet(keys))
		if err != nil {
			w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+os.Getenv("PUBLIC_URL")+`/.well-known/oauth-protected-resource"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		iss, _ := tok.Issuer()
		exp, _ := tok.Expiration()
		aud, _ := tok.Audience()
		var clientID string
		_ = tok.Get("client_id", &clientID)
		fmt.Printf("token iss=%s aud=%v client_id=%q exp=%v\n", iss, aud, clientID, exp)
		mcpHandler.ServeHTTP(w, r)
	})
	mux.HandleFunc("/.well-known/oauth-protected-resource", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"resource":              os.Getenv("PUBLIC_URL") + "/mcp",
			"authorization_servers": []string{supabase + "/auth/v1"},
		})
	})
	mux.HandleFunc("/oauth/consent", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, consentPage, supabase, os.Getenv("SUPABASE_ANON_KEY"))
	})
	must(http.ListenAndServe(":8099", mux))
}

const consentPage = `<!doctype html><meta charset=utf-8><title>Consent</title>
<body><pre id=out>loading</pre><button id=ok>Approve</button> <button id=no>Deny</button>
<script type=module>
import { createClient } from "https://esm.sh/@supabase/supabase-js@2";
const sb = createClient(%q, %q);
const id = new URLSearchParams(location.search).get("authorization_id");
const out = document.getElementById("out");
const { data, error } = await sb.auth.oauth.getAuthorizationDetails(id);
out.textContent = JSON.stringify(error ?? data, null, 2);
const go = async (fn) => { const r = await fn(id); out.textContent = JSON.stringify(r, null, 2); if (r.data?.redirect_url) location.href = r.data.redirect_url; };
document.getElementById("ok").onclick = () => go((i) => sb.auth.oauth.approveAuthorization(i));
document.getElementById("no").onclick = () => go((i) => sb.auth.oauth.denyAuthorization(i));
</script></body>`
