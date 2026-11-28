package main

import (
	"context"
	"encoding/json"
	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/larksuite/oapi-sdk-go/v3/ws"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--smoke" {
		if err := runSmoke(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "setup" {
		if err := runSetup(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	path := os.Getenv("FEISHU_SHELL_CONFIG")
	if path == "" {
		path = "config.yaml"
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		log.Fatal(err)
	}
	sess, err := NewSession(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()
	d := dispatcher.NewEventDispatcher(cfg.VerificationToken, cfg.EncryptKey).OnP2MessageReceiveV1(func(ctx context.Context, data *larkim.P2MessageReceiveV1) error {
		if data == nil || data.Event == nil || data.Event.Message == nil || data.Event.Sender == nil || data.Event.Sender.SenderId == nil || data.Event.Sender.SenderId.OpenId == nil {
			return nil
		}
		if data.Event.Message.ChatType == nil || *data.Event.Message.ChatType != "p2p" {
			return nil
		}
		if data.Event.Sender.SenderType != nil && *data.Event.Sender.SenderType != "user" {
			return nil
		}
		id := *data.Event.Sender.SenderId.OpenId
		if !cfg.Allowed(id) {
			log.Printf("rejected unauthorized open_id=%s", id)
			return nil
		}
		if data.Event.Message.MessageId == nil || sess.Seen(*data.Event.Message.MessageId) {
			return nil
		}
		text := extractText(data.Event.Message.Content)
		if text == "" {
			return nil
		}
		log.Printf("command open_id=%s text=%q", id, text)
		return sess.Handle(ctx, text, func(s string) error { return SendText(ctx, cfg, id, s) })
	})
	wsOptions := []ws.ClientOption{ws.WithEventHandler(d)}
	if cfg.Domain == "lark" {
		wsOptions = append(wsOptions, ws.WithDomain(openBase(cfg.Domain)))
	}
	client := ws.NewClient(cfg.AppID, cfg.AppSecret, wsOptions...)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	for ctx.Err() == nil {
		log.Printf("connecting to Feishu WebSocket")
		if err := client.Start(ctx); err != nil && ctx.Err() == nil {
			log.Printf("connection ended: %v; retrying", err)
			time.Sleep(3 * time.Second)
		}
	}
}
func extractText(content *string) string {
	if content == nil {
		return ""
	}
	var v struct {
		Text string `json:"text"`
	}
	if json.Unmarshal([]byte(*content), &v) == nil {
		return strings.TrimSpace(v.Text)
	}
	return strings.TrimSpace(*content)
}
