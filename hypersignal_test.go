package events

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/nbd-wtf/go-nostr"
)

func TestValidateHyperSignalEvent_Authorization(t *testing.T) {
	tests := []struct {
		name          string
		pubKey        string
		authorized    []string
		wantErr       bool
		expectedError string
	}{
		{
			name:       "Authorized Pubkey",
			pubKey:     TestAuthorizedPubkey,
			authorized: []string{TestAuthorizedPubkey},
			wantErr:    false,
		},
		{
			name:          "Unauthorized Pubkey",
			pubKey:        TestUnauthorizedPubkey,
			authorized:    []string{TestAuthorizedPubkey},
			wantErr:       true,
			expectedError: "restricted: your public key is not authorized",
		},
		{
			name:          "Empty Authorized List",
			pubKey:        TestAuthorizedPubkey,
			authorized:    []string{},
			wantErr:       true,
			expectedError: "restricted: your public key is not authorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewValidHyperSignalEvent()
			event.PubKey = tt.pubKey

			err := ValidateHyperSignalEvent(event, tt.authorized)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got none")
				}
				if !strings.Contains(err.Error(), tt.expectedError) {
					t.Errorf("expected error containing %q, got %q", tt.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestValidateHyperSignalEvent_RequiredTags(t *testing.T) {
	tests := []struct {
		name          string
		modifyEvent   func(*nostr.Event)
		wantErr       bool
		expectedError string
	}{
		{
			name:        "Valid Event",
			modifyEvent: func(e *nostr.Event) {},
			wantErr:     false,
		},
		{
			name: "Missing D Tag",
			modifyEvent: func(e *nostr.Event) {
				// Filter out d tag
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "d" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "missing required 'd' tag",
		},
		{
			name: "Missing Version Tag",
			modifyEvent: func(e *nostr.Event) {
				// Filter out version tag
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "version" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "required tag 'version' must appear exactly once",
		},
		{
			name: "Duplicate Version Tag",
			modifyEvent: func(e *nostr.Event) {
				e.Tags = append(e.Tags, nostr.Tag{"version", "v1.0.1"})
			},
			wantErr:       true,
			expectedError: "required tag 'version' must appear exactly once",
		},
		{
			name: "Missing Hash Tag",
			modifyEvent: func(e *nostr.Event) {
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "hash" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "required tag 'hash' must appear exactly once",
		},
		{
			name: "Missing Network Tag",
			modifyEvent: func(e *nostr.Event) {
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "network" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "required tag 'network' must appear exactly once",
		},
		{
			name: "Missing Action Tag",
			modifyEvent: func(e *nostr.Event) {
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "action" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "required tag 'action' must appear exactly once",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewValidHyperSignalEvent()
			tt.modifyEvent(event)

			err := ValidateHyperSignalEvent(event, []string{TestAuthorizedPubkey})
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got none")
				}
				if !strings.Contains(err.Error(), tt.expectedError) {
					t.Errorf("expected error containing %q, got %q", tt.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestValidateHyperSignalEvent_ValidationRules(t *testing.T) {
	tests := []struct {
		name          string
		modifyEvent   func(*nostr.Event)
		wantErr       bool
		expectedError string
	}{
		{
			name: "Invalid Version Format",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "version" {
						e.Tags[i][1] = "invalid-version"
					}
				}
			},
			wantErr:       true,
			expectedError: "invalid version format",
		},
		{
			name: "Invalid Hash Length",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "hash" {
						e.Tags[i][1] = "deadbeef" // Too short
					}
				}
			},
			wantErr:       true,
			expectedError: "invalid hash format",
		},
		{
			name: "Invalid Hash Characters",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "hash" {
						e.Tags[i][1] = strings.Repeat("z", 64) // Invalid hex
					}
				}
			},
			wantErr:       true,
			expectedError: "invalid hash format",
		},
		{
			name: "Invalid Action",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action" {
						e.Tags[i][1] = "destroy"
					}
				}
			},
			wantErr:       true,
			expectedError: "must be either 'upgrade' or 'reboot'",
		},
		{
			name: "Empty Content",
			modifyEvent: func(e *nostr.Event) {
				e.Content = ""
			},
			wantErr:       true,
			expectedError: "content must be a human-readable string",
		},
		{
			name: "Wrong Kind",
			modifyEvent: func(e *nostr.Event) {
				e.Kind = KindActionAck
			},
			wantErr:       true,
			expectedError: "unexpected event kind",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewValidHyperSignalEvent()
			tt.modifyEvent(event)

			err := ValidateHyperSignalEvent(event, []string{TestAuthorizedPubkey})
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got none")
				}
				if !strings.Contains(err.Error(), tt.expectedError) {
					t.Errorf("expected error containing %q, got %q", tt.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestValidateHyperSignalEvent_RebootRules(t *testing.T) {
	tests := []struct {
		name          string
		modifyEvent   func(*nostr.Event)
		wantErr       bool
		expectedError string
	}{
		{
			name: "Valid Reboot",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action" {
						e.Tags[i][1] = ActionReboot
					}
				}
				e.Tags = append(e.Tags, nostr.Tag{"genesis_url", "https://example.com/genesis.json"})
				e.Tags = append(e.Tags, nostr.Tag{"required_by", fmt.Sprintf("%d", time.Now().Add(1*time.Hour).Unix())})
			},
			wantErr: false,
		},
		{
			name: "Reboot Missing Genesis URL",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action" {
						e.Tags[i][1] = ActionReboot
					}
				}
				e.Tags = append(e.Tags, nostr.Tag{"required_by", fmt.Sprintf("%d", time.Now().Add(1*time.Hour).Unix())})
			},
			wantErr:       true,
			expectedError: "requires exactly one 'genesis_url'",
		},
		{
			name: "Reboot Invalid Genesis URL",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action" {
						e.Tags[i][1] = ActionReboot
					}
				}
				e.Tags = append(e.Tags, nostr.Tag{"genesis_url", "not-a-url"})
				e.Tags = append(e.Tags, nostr.Tag{"required_by", fmt.Sprintf("%d", time.Now().Add(1*time.Hour).Unix())})
			},
			wantErr:       true,
			expectedError: "invalid 'genesis_url'",
		},
		{
			name: "Reboot Missing Required By",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action" {
						e.Tags[i][1] = ActionReboot
					}
				}
				e.Tags = append(e.Tags, nostr.Tag{"genesis_url", "https://example.com/genesis.json"})
				// Missing required_by
			},
			wantErr:       true,
			expectedError: "requires exactly one 'genesis_url' and one 'required_by'",
		},
		{
			name: "Reboot Invalid Required By Format",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action" {
						e.Tags[i][1] = ActionReboot
					}
				}
				e.Tags = append(e.Tags, nostr.Tag{"genesis_url", "https://example.com/genesis.json"})
				e.Tags = append(e.Tags, nostr.Tag{"required_by", "not-a-timestamp"})
			},
			wantErr:       true,
			expectedError: "must be a valid unix timestamp",
		},
		{
			name: "Reboot Past Required By",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action" {
						e.Tags[i][1] = ActionReboot
					}
				}
				e.Tags = append(e.Tags, nostr.Tag{"genesis_url", "https://example.com/genesis.json"})
				e.Tags = append(e.Tags, nostr.Tag{"required_by", fmt.Sprintf("%d", time.Now().Add(-1*time.Hour).Unix())})
			},
			wantErr:       true,
			expectedError: "timestamp must be in the future",
		},
		{
			name: "Duplicate Genesis URL",
			modifyEvent: func(e *nostr.Event) {
				e.Tags = append(e.Tags, nostr.Tag{"genesis_url", "https://example.com/1"})
				e.Tags = append(e.Tags, nostr.Tag{"genesis_url", "https://example.com/2"})
			},
			wantErr:       true,
			expectedError: "'genesis_url' tag must appear at most once",
		},
		{
			name: "Duplicate Required By",
			modifyEvent: func(e *nostr.Event) {
				e.Tags = append(e.Tags, nostr.Tag{"required_by", "123"})
				e.Tags = append(e.Tags, nostr.Tag{"required_by", "456"})
			},
			wantErr:       true,
			expectedError: "'required_by' tag must appear at most once",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewValidHyperSignalEvent()
			tt.modifyEvent(event)

			err := ValidateHyperSignalEvent(event, []string{TestAuthorizedPubkey})
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error but got none")
				}
				if !strings.Contains(err.Error(), tt.expectedError) {
					t.Errorf("expected error containing %q, got %q", tt.expectedError, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}
