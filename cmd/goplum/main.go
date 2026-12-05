package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/csmith/envflag/v2"
	"github.com/csmith/slogflags"
	"github.com/greboid/irc-bot/v5/plugins"
	"github.com/greboid/irc-bot/v5/rpc"
)

var (
	RPCHost       = flag.String("rpc-host", "localhost", "gRPC server to connect to")
	RPCPort       = flag.Int("rpc-port", 8001, "gRPC server port")
	RPCToken      = flag.String("rpc-token", "", "gRPC authentication token")
	Channel       = flag.String("channel", "", "Channel to send messages to")
	Secret        = flag.String("secret", "", "Secret for masking url")
	MessagePrefix = flag.String("message-prefix", "", "Prefix to add to the start of each message")
	helper        *plugins.PluginHelper
)

func main() {
	envflag.Parse()
	slogflags.Logger(slogflags.WithSetDefault(true))
	slog.Info("Creating goplum RPC client")
	var err error
	helper, err = plugins.NewHelper(fmt.Sprintf("%s:%d", *RPCHost, uint16(*RPCPort)), *RPCToken)
	if err != nil {
		slog.Error("Unable to create plugin helper", "error", err)
		os.Exit(1)
	}
	err = helper.RegisterWebhook("goplum", handleGoPlum)
	if err != nil {
		slog.Error("Unable to register webhook", "error", err)
		os.Exit(1)
	}
	slog.Info("Exiting")
}

func handleGoPlum(request *rpc.HttpRequest) *rpc.HttpResponse {
	if request.Path != fmt.Sprintf("/goplum/%s", *Secret) {
		return &rpc.HttpResponse{
			Status: http.StatusNotFound,
			Body:   []byte("Not found."),
		}
	}
	go func() {
		slog.Info("Received goplum notification")
		data := GoPlumHook{}
		err := json.Unmarshal(request.Body, &data)
		if err != nil {
			slog.Error("Unable to handle webhook", "error", err)
			return
		}
		if len(data.Text) == 0 {
			slog.Debug("Invalid webhook received")
			return
		}
		message := fmt.Sprintf("Monitoring: %s", data.Text)
		if *MessagePrefix != "" {
			message = fmt.Sprintf("%s %s", *MessagePrefix, message)
		}
		err = helper.SendChannelMessage(*Channel, message)
		if err != nil {
			slog.Error("Error sending channel message", "error", err)
		}
	}()
	return &rpc.HttpResponse{
		Body:   []byte("Delivered"),
		Status: http.StatusOK,
	}
}

type GoPlumHook struct {
	Text       string `json:"text"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	LastResult struct {
		State  string    `json:"state"`
		Time   time.Time `json:"time"`
		Detail string    `json:"detail"`
	} `json:"last_result"`
	PreviousState string `json:"previous_state"`
	NewState      string `json:"new_state"`
}
