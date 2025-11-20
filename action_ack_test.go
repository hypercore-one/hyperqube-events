package events

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nbd-wtf/go-nostr"
)

func TestValidateActionAckEvent(t *testing.T) {
	tests := []struct {
		name          string
		modifyEvent   func(*nostr.Event)
		wantErr       bool
		expectedError string
	}{
		{
			name:        "Valid Success Ack",
			modifyEvent: func(e *nostr.Event) {},
			wantErr:     false,
		},
		{
			name: "Multiple A Tags (Allowed)",
			modifyEvent: func(e *nostr.Event) {
				e.Tags = append(e.Tags, nostr.Tag{"a", fmt.Sprintf("%d:1111111111111111111111111111111111111111111111111111111111111111:hyperqube", KindHyperSignal)})
			},
			wantErr: false,
		},
		{
			name: "Missing P Tag",
			modifyEvent: func(e *nostr.Event) {
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "p" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "missing required 'p' tag",
		},
		{
			name: "Missing A Tag",
			modifyEvent: func(e *nostr.Event) {
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "a" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "missing required 'a' tag",
		},
		{
			name: "Invalid A Tag Format",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "a" {
						e.Tags[i][1] = "invalid-a-tag-format"
					}
				}
			},
			wantErr:       true,
			expectedError: "invalid 'a' tag format",
		},
		{
			name: "Invalid A Tag Pubkey Length",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "a" {
						e.Tags[i][1] = fmt.Sprintf("%d:%s:hyperqube", KindHyperSignal, strings.Repeat("0", 63))
					}
				}
			},
			wantErr:       true,
			expectedError: "invalid 'a' tag format",
		},
		{
			name: "Invalid A Tag Pubkey Hex",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "a" {
						e.Tags[i][1] = fmt.Sprintf("%d:%s:hyperqube", KindHyperSignal, strings.Repeat("z", 64))
					}
				}
			},
			wantErr:       true,
			expectedError: "invalid pubkey in 'a' tag",
		},
		{
			name: "Only Empty A Tag",
			modifyEvent: func(e *nostr.Event) {
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "a" {
						newTags = append(newTags, tag)
					}
				}
				newTags = append(newTags, nostr.Tag{"a"})
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "'a' tag cannot be empty",
		},
		{
			name: "Invalid P Tag",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "p" {
						e.Tags[i][1] = "invalid-pubkey"
					}
				}
			},
			wantErr:       true,
			expectedError: "invalid pubkey in 'p' tag",
		},
		{
			name: "Empty A Tag Value",
			modifyEvent: func(e *nostr.Event) {
				e.Tags = append(e.Tags, nostr.Tag{"a"})
			},
			wantErr:       true,
			expectedError: "'a' tag cannot be empty",
		},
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
			name: "Invalid Action",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action" {
						e.Tags[i][1] = "destroy"
					}
				}
			},
			wantErr:       true,
			expectedError: "'action' tag must be either 'upgrade' or 'reboot'",
		},
		{
			name: "Invalid Status",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "status" {
						e.Tags[i][1] = "unknown"
					}
				}
			},
			wantErr:       true,
			expectedError: "'status' tag should be 'success' or 'failure'",
		},
		{
			name: "Failure Status Missing Error",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "status" {
						e.Tags[i][1] = StatusFailure
					}
				}
				e.Content = "Upgrade failed"
				// Missing error tag
			},
			wantErr:       true,
			expectedError: "'failure' status requires 'error' tag",
		},
		{
			name: "Failure Status With Error",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "status" {
						e.Tags[i][1] = StatusFailure
					}
				}
				e.Tags = append(e.Tags, nostr.Tag{"error", "Something went wrong"})
				e.Content = "Upgrade failed"
			},
			wantErr: false,
		},
		{
			name: "Duplicate Error Tag",
			modifyEvent: func(e *nostr.Event) {
				e.Tags = append(e.Tags, nostr.Tag{"error", "Error 1"})
				e.Tags = append(e.Tags, nostr.Tag{"error", "Error 2"})
			},
			wantErr:       true,
			expectedError: "'error' tag must appear at most once",
		},
		{
			name: "Missing Node ID",
			modifyEvent: func(e *nostr.Event) {
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "node_id" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "required tag 'node_id' must appear exactly once",
		},
		{
			name: "Missing Action At",
			modifyEvent: func(e *nostr.Event) {
				var newTags nostr.Tags
				for _, tag := range e.Tags {
					if tag[0] != "action_at" {
						newTags = append(newTags, tag)
					}
				}
				e.Tags = newTags
			},
			wantErr:       true,
			expectedError: "required tag 'action_at' must appear exactly once",
		},
		{
			name: "Invalid Action At Format",
			modifyEvent: func(e *nostr.Event) {
				for i, tag := range e.Tags {
					if tag[0] == "action_at" {
						e.Tags[i][1] = "not-a-timestamp"
					}
				}
			},
			wantErr:       true,
			expectedError: "'action_at' must be a valid unix timestamp",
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
			name: "Empty P Tag Value",
			modifyEvent: func(e *nostr.Event) {
				e.Tags = append(e.Tags, nostr.Tag{"p"})
			},
			wantErr:       true,
			expectedError: "'p' tag cannot be empty",
		},
		{
			name: "Wrong Kind (Error)",
			modifyEvent: func(e *nostr.Event) {
				e.Kind = KindHyperSignal
			},
			wantErr:       true,
			expectedError: "unexpected event kind",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := NewValidActionAckEvent()
			tt.modifyEvent(event)

			err := ValidateActionAckEvent(event)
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
