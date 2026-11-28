package main

import (
	"context"
	"encoding/json"
	"github.com/larksuite/oapi-sdk-go/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
)

func SendText(ctx context.Context, c Config, openID, text string) error {
	client := lark.NewClient(c.AppID, c.AppSecret, lark.WithOpenBaseUrl(openBase(c.Domain)))
	for _, part := range chunk(text, c.MaxMessageBytes) {
		content, _ := json.Marshal(map[string]string{"text": part})
		_, err := client.Im.Message.Create(ctx, larkim.NewCreateMessageReqBuilder().ReceiveIdType("open_id").Body(
			larkim.NewCreateMessageReqBodyBuilder().ReceiveId(openID).MsgType("text").Content(string(content)).Build()).Build())
		if err != nil {
			return err
		}
	}
	return nil
}

func chunk(s string, n int) []string {
	if n < 1 {
		n = 2800
	}
	out := []string{}
	for len(s) > n {
		cut := n
		for cut > 0 && (s[cut]&0xc0) == 0x80 {
			cut--
		}
		out = append(out, s[:cut])
		s = s[cut:]
	}
	if s != "" {
		out = append(out, s)
	}
	return out
}
