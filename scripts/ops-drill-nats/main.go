package main

import (
	"fmt"
	"os"

	"github.com/nats-io/nats.go"
)

func main() {
	nc, err := nats.Connect(os.Getenv("NATS_URL"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer nc.Close()
	js, err := nc.JetStream()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if _, err := js.StreamInfo("MALL"); err != nil {
		if _, err := js.AddStream(&nats.StreamConfig{Name: "MALL", Subjects: []string{"shop.>"}, Storage: nats.FileStorage}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	switch os.Getenv("ACTION") {
	case "publish":
		body, err := os.ReadFile(os.Getenv("PAYLOAD_FILE"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		msg := nats.NewMsg(os.Getenv("SUBJECT"))
		msg.Data = body
		if id := os.Getenv("MSG_ID"); id != "" {
			msg.Header.Set("Nats-Msg-Id", id)
		}
		if _, err := js.PublishMsg(msg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("published")
	case "msgs":
		info, err := js.StreamInfo("MALL")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println(info.State.Msgs)
	case "last":
		msg, err := js.GetLastMsg("MALL", os.Getenv("SUBJECT"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Stdout.Write(msg.Data)
	default:
		os.Exit(2)
	}
}
