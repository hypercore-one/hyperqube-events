package events

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nbd-wtf/go-nostr"
	"golang.org/x/mod/semver"
)

func ValidateActionAckEvent(event *nostr.Event) error {
	if event.Kind != KindActionAck {
		return fmt.Errorf("action-ack: unexpected event kind %d, want %d", event.Kind, KindActionAck)
	}
	requiredUniqueTags := []string{TagVersion, TagNetwork, TagAction, TagStatus, TagNodeID, TagActionAt}
	for _, tag := range requiredUniqueTags {
		if !HasUniqueTag(event, tag) {
			return fmt.Errorf("action-ack: required tag '%s' must appear exactly once", tag)
		}
	}

	pTags := GetTags(event, TagP)
	if len(pTags) == 0 {
		return fmt.Errorf("action-ack: missing required 'p' tag")
	}
	for _, tagParts := range pTags {
		if len(tagParts) < 1 {
			return fmt.Errorf("action-ack: 'p' tag cannot be empty")
		}
		if !IsValidHex(tagParts[0], 64) {
			return fmt.Errorf("action-ack: invalid pubkey in 'p' tag")
		}
	}

	aTags := GetTags(event, TagA)
	if len(aTags) == 0 {
		return fmt.Errorf("action-ack: missing required 'a' tag")
	}
	for _, tagParts := range aTags {
		if len(tagParts) < 1 {
			return fmt.Errorf("action-ack: 'a' tag cannot be empty")
		}
		aTagValue := tagParts[0]
		parts := strings.Split(aTagValue, ":")
		if len(parts) != 3 || parts[0] != fmt.Sprintf("%d", KindHyperSignal) || len(parts[1]) != 64 || parts[2] != IdentifierHyperqube {
			return fmt.Errorf("action-ack: invalid 'a' tag format (should be '%d:<64_hex_pubkey>:hyperqube')", KindHyperSignal)
		}
		if !IsValidHex(parts[1], 64) {
			return fmt.Errorf("action-ack: invalid pubkey in 'a' tag")
		}
	}

	version := GetTagValue(event, TagVersion)
	if !semver.IsValid(version) {
		return fmt.Errorf("action-ack: invalid version format '%s', must be SemVer (e.g. v1.0.0)", version)
	}

	actionTag := GetTagValue(event, TagAction)
	if actionTag != ActionUpgrade && actionTag != ActionReboot {
		return fmt.Errorf("action-ack: 'action' tag must be either 'upgrade' or 'reboot'")
	}

	statusTag := GetTagValue(event, TagStatus)
	if statusTag != StatusSuccess && statusTag != StatusFailure {
		return fmt.Errorf("action-ack: 'status' tag should be 'success' or 'failure'")
	}

	errorTags := GetTags(event, TagError)
	if len(errorTags) > 1 {
		return fmt.Errorf("action-ack: 'error' tag must appear at most once")
	}

	if statusTag == StatusFailure && len(errorTags) == 0 {
		return fmt.Errorf("action-ack: 'failure' status requires 'error' tag")
	}

	actionAtStr := GetTagValue(event, TagActionAt)
	if _, err := strconv.ParseInt(actionAtStr, 10, 64); err != nil {
		return fmt.Errorf("action-ack: 'action_at' must be a valid unix timestamp")
	}

	if len(event.Content) == 0 {
		return fmt.Errorf("action-ack: content must be a human-readable string")
	}
	return nil
}
