package events

import (
	"fmt"

	"github.com/nbd-wtf/go-nostr"
)

const (
	TestAuthorizedPubkey   = "0000000000000000000000000000000000000000000000000000000000000001"
	TestUnauthorizedPubkey = "0000000000000000000000000000000000000000000000000000000000000002"
	TestValidHash          = "0000000000000000000000000000000000000000000000000000000000000000"
	TestValidPTag          = "0000000000000000000000000000000000000000000000000000000000000000"
	TestNodeID             = "node-1"
	TestNetwork            = "hqz"
	TestVersion            = "v1.0.0"
)

func NewValidHyperSignalEvent() *nostr.Event {
	return &nostr.Event{
		Kind:      KindHyperSignal,
		PubKey:    TestAuthorizedPubkey,
		CreatedAt: nostr.Timestamp(1700000000),
		Tags: nostr.Tags{
			{"d", IdentifierHyperqube},
			{"version", TestVersion},
			{"hash", TestValidHash},
			{"network", TestNetwork},
			{"action", ActionUpgrade},
		},
		Content: "Upgrade to v1.0.0",
	}
}

func NewValidActionAckEvent() *nostr.Event {
	return &nostr.Event{
		Kind:      KindActionAck,
		CreatedAt: nostr.Timestamp(1700000000), // Fixed timestamp
		Tags: nostr.Tags{
			{"a", fmt.Sprintf("%d:%s:%s", KindHyperSignal, TestAuthorizedPubkey, IdentifierHyperqube)},
			{"p", TestValidPTag},
			{"version", TestVersion},
			{"network", TestNetwork},
			{"action", ActionUpgrade},
			{"status", StatusSuccess},
			{"node_id", TestNodeID},
			{"action_at", "1700000000"},
		},
		Content: "Upgrade successful",
	}
}
