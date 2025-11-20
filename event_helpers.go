package events

import (
	"encoding/hex"
	"fmt"

	"github.com/nbd-wtf/go-nostr"
)

func ValidateKind(event *nostr.Event) error {
	if event.Kind != KindHyperSignal && event.Kind != KindActionAck {
		return fmt.Errorf("unsupported kind: %d", event.Kind)
	}
	return nil
}

func HasTag(event *nostr.Event, name string) bool {
	for _, tag := range event.Tags {
		if len(tag) > 0 && tag[0] == name {
			return true
		}
	}
	return false
}

func HasUniqueTag(event *nostr.Event, name string) bool {
	count := 0
	for _, tag := range event.Tags {
		if len(tag) > 0 && tag[0] == name {
			count++
			if count > 1 {
				return false
			}
		}
	}
	return count == 1
}

func HasTagWithValue(event *nostr.Event, name string, value string) bool {
	for _, tag := range event.Tags {
		if len(tag) > 1 && tag[0] == name && tag[1] == value {
			return true
		}
	}
	return false
}

func GetTagValue(event *nostr.Event, name string) string {
	for _, tag := range event.Tags {
		if len(tag) > 1 && tag[0] == name {
			return tag[1]
		}
	}
	return ""
}

func GetTags(event *nostr.Event, name string) [][]string {
	var result [][]string
	for _, tag := range event.Tags {
		if len(tag) > 0 && tag[0] == name {
			if len(tag) > 1 {
				result = append(result, tag[1:])
			} else {
				result = append(result, []string{})
			}
		}
	}
	return result
}

func IsValidHex(s string, length int) bool {
	if len(s) != length {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
