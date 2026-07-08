package events

import (
	"context"
	"encoding/json"
	"log"

	fabricsdk "github.com/muhammadtalha198/fabricsdk"
)

// StartChaincodeEventListener listens to Fabric chaincode events on the given client
// and publishes them to the in-memory hub for SSE clients.
//
// The chaincodeLabel is included in every published EventMessage so consumers can
// distinguish events emitted by user-profile vs business-profile (or any other)
// chaincode when multiple listeners feed the same hub.
func StartChaincodeEventListener(ctx context.Context, fc *fabricsdk.FabricClient, hub *Hub, chaincodeLabel string) error {
	eventCh, err := fc.Events(ctx)
	if err != nil {
		return err
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-eventCh:
				if !ok {
					return
				}

				var payload interface{}
				if len(ev.Payload) > 0 {
					if err := json.Unmarshal(ev.Payload, &payload); err != nil {
						// Fallback to raw payload string if not JSON.
						payload = string(ev.Payload)
					}
				}

				hub.Publish(NewMessage(
					chaincodeLabel,
					ev.EventName,
					ev.TxID,
					ev.BlockNumber,
					payload,
				))
			}
		}
	}()

	log.Printf("event listener started for chaincode=%s", chaincodeLabel)
	return nil
}
