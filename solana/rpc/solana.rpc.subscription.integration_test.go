package rpc

import (
	"context"
	"testing"
	"time"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/solana/model"
)

func TestPublicWS_SlotSubscribe(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client := newPublicWSClient(t, ctx)
	throttlePublicRPC(t)
	subscription, err := client.SlotSubscribe(context.Background())
	if err != nil {
		t.Fatalf("SlotSubscribe: %v", err)
	}
	defer subscription.Unsubscribe()

	select {
	case event, ok := <-subscription.Events:
		if !ok {
			t.Fatal("subscription events closed")
		}
		if event.Error != nil {
			t.Fatalf("slot event error: %v", event.Error)
		}
		var slot model.SlotUpdate
		if err := jsonrpc.Unmarshal(event.Data, &slot); err != nil {
			t.Fatalf("unmarshal slot event: %v; raw=%s", err, event.Data)
		}
		if slot.Slot == 0 {
			t.Fatalf("slot update has zero slot: %s", event.Data)
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for slot event: %v", ctx.Err())
	}
}

func TestPublicWS_SubscribeSlotConvenience(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client := newPublicWSClient(t, ctx)
	throttlePublicRPC(t)
	events, err := client.SubscribeSlot(context.Background())
	if err != nil {
		t.Fatalf("SubscribeSlot: %v", err)
	}

	select {
	case event, ok := <-events:
		if !ok {
			t.Fatal("slot events closed")
		}
		if event.Error != nil {
			t.Fatalf("slot event error: %v", event.Error)
		}
		if event.Data == 0 {
			t.Fatal("SubscribeSlot returned zero slot")
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for slot event: %v", ctx.Err())
	}
}
