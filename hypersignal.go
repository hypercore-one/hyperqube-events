package events

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/nbd-wtf/go-nostr"
	"golang.org/x/mod/semver"
)

func ValidateHyperSignalEvent(event *nostr.Event, authorizedPubkeys []string) error {
	if event.Kind != KindHyperSignal {
		return fmt.Errorf("hypersignal: unexpected event kind %d, want %d", event.Kind, KindHyperSignal)
	}
	isAuthorized := slices.Contains(authorizedPubkeys, event.PubKey)
	if !isAuthorized {
		return fmt.Errorf("restricted: your public key is not authorized to publish Kind %d events", KindHyperSignal)
	}

	if !HasTagWithValue(event, TagD, IdentifierHyperqube) {
		return fmt.Errorf("hyperqube: missing required 'd' tag with value 'hyperqube'")
	}

	requiredUniqueTags := []string{TagVersion, TagHash, TagNetwork, TagAction}
	for _, tag := range requiredUniqueTags {
		if !HasUniqueTag(event, tag) {
			return fmt.Errorf("hyperqube: required tag '%s' must appear exactly once", tag)
		}
	}

	version := GetTagValue(event, TagVersion)
	if !semver.IsValid(version) {
		return fmt.Errorf("hyperqube: invalid version format '%s', must be SemVer (e.g. v1.0.0)", version)
	}

	hash := GetTagValue(event, TagHash)
	if !IsValidHex(hash, 64) { // SHA256 is 64 chars
		return fmt.Errorf("hyperqube: invalid hash format, must be 64-character hex string")
	}

	actionTag := GetTagValue(event, TagAction)
	if actionTag != ActionUpgrade && actionTag != ActionReboot {
		return fmt.Errorf("hyperqube: 'action' tag must be either 'upgrade' or 'reboot'")
	}

	genesisTags := GetTags(event, TagGenesisURL)
	if len(genesisTags) > 1 {
		return fmt.Errorf("hyperqube: 'genesis_url' tag must appear at most once")
	}

	requiredByTags := GetTags(event, TagRequiredBy)
	if len(requiredByTags) > 1 {
		return fmt.Errorf("hyperqube: 'required_by' tag must appear at most once")
	}

	if actionTag == ActionReboot {
		if len(genesisTags) != 1 || len(requiredByTags) != 1 {
			return fmt.Errorf("hyperqube: 'reboot' action requires exactly one 'genesis_url' and one 'required_by' tag")
		}

		genesisURL := genesisTags[0][0]
		if _, err := url.ParseRequestURI(genesisURL); err != nil {
			return fmt.Errorf("hyperqube: invalid 'genesis_url'")
		}

		requiredByStr := requiredByTags[0][0]
		requiredBy, err := strconv.ParseInt(requiredByStr, 10, 64)
		if err != nil {
			return fmt.Errorf("hyperqube: 'required_by' must be a valid unix timestamp")
		}
		if requiredBy <= time.Now().Unix() {
			return fmt.Errorf("hyperqube: 'required_by' timestamp must be in the future")
		}
	}

	if len(event.Content) == 0 {
		return fmt.Errorf("hyperqube: content must be a human-readable string")
	}
	return nil
}
