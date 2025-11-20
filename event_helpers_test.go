package events

import (
	"testing"

	"github.com/nbd-wtf/go-nostr"
)

func TestValidateKind(t *testing.T) {
	tests := []struct {
		name    string
		kind    int
		wantErr bool
	}{
		{"HyperSignal", KindHyperSignal, false},
		{"ActionAck", KindActionAck, false},
		{"TextNote", nostr.KindTextNote, true},
		{"Metadata", nostr.KindProfileMetadata, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := &nostr.Event{Kind: tt.kind}
			err := ValidateKind(event)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateKind() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestHasTag(t *testing.T) {
	event := &nostr.Event{
		Tags: nostr.Tags{
			{"t1", "v1"},
			{"t2"},
		},
	}

	if !HasTag(event, "t1") {
		t.Error("HasTag(t1) should be true")
	}
	if !HasTag(event, "t2") {
		t.Error("HasTag(t2) should be true")
	}
	if HasTag(event, "t3") {
		t.Error("HasTag(t3) should be false")
	}
}

func TestHasUniqueTag(t *testing.T) {
	event := &nostr.Event{
		Tags: nostr.Tags{
			{"unique", "v1"},
			{"duplicate", "v1"},
			{"duplicate", "v2"},
		},
	}

	if !HasUniqueTag(event, "unique") {
		t.Error("HasUniqueTag(unique) should be true")
	}
	if HasUniqueTag(event, "duplicate") {
		t.Error("HasUniqueTag(duplicate) should be false")
	}
	if HasUniqueTag(event, "missing") {
		t.Error("HasUniqueTag(missing) should be false")
	}
}

func TestHasTagWithValue(t *testing.T) {
	event := &nostr.Event{
		Tags: nostr.Tags{
			{"key", "value"},
			{"key", "other"},
		},
	}

	if !HasTagWithValue(event, "key", "value") {
		t.Error("HasTagWithValue(key, value) should be true")
	}
	if !HasTagWithValue(event, "key", "other") {
		t.Error("HasTagWithValue(key, other) should be true")
	}
	if HasTagWithValue(event, "key", "missing") {
		t.Error("HasTagWithValue(key, missing) should be false")
	}
	if HasTagWithValue(event, "missing", "value") {
		t.Error("HasTagWithValue(missing, value) should be false")
	}
}

func TestGetTagValue(t *testing.T) {
	event := &nostr.Event{
		Tags: nostr.Tags{
			{"key", "value"},
			{"empty"},
		},
	}

	if val := GetTagValue(event, "key"); val != "value" {
		t.Errorf("GetTagValue(key) = %q, want %q", val, "value")
	}
	if val := GetTagValue(event, "empty"); val != "" {
		t.Errorf("GetTagValue(empty) = %q, want %q", val, "")
	}
	if val := GetTagValue(event, "missing"); val != "" {
		t.Errorf("GetTagValue(missing) = %q, want %q", val, "")
	}
}

func TestGetTags(t *testing.T) {
	event := &nostr.Event{
		Tags: nostr.Tags{
			{"t", "v1"},
			{"t", "v2", "extra"},
			{"other", "v3"},
			{"empty_val"},
		},
	}

	tags := GetTags(event, "t")
	if len(tags) != 2 {
		t.Fatalf("GetTags(t) returned %d tags, want 2", len(tags))
	}
	if tags[0][0] != "v1" {
		t.Errorf("tag 0 value = %q, want v1", tags[0][0])
	}
	if tags[1][0] != "v2" || tags[1][1] != "extra" {
		t.Errorf("tag 1 values = %v, want [v2 extra]", tags[1])
	}

	emptyVal := GetTags(event, "empty_val")
	if len(emptyVal) != 1 {
		t.Fatalf("GetTags(empty_val) returned %d tags, want 1", len(emptyVal))
	}
	if len(emptyVal[0]) != 0 {
		t.Errorf("tag 0 length = %d, want 0", len(emptyVal[0]))
	}

	empty := GetTags(event, "missing")
	if len(empty) != 0 {
		t.Errorf("GetTags(missing) returned %d tags, want 0", len(empty))
	}
}

func TestIsValidHex(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		length int
		want   bool
	}{
		{"Valid 64 char", "0000000000000000000000000000000000000000000000000000000000000000", 64, true},
		{"Valid 6 char", "aabbcc", 6, true},
		{"Invalid Length", "aabbcc", 4, false},
		{"Invalid Chars", "zzzzzz", 6, false},
		{"Odd Length", "abc", 3, false}, // Hex decoding usually requires even length, but our check is length first
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidHex(tt.s, tt.length); got != tt.want {
				t.Errorf("IsValidHex(%q, %d) = %v, want %v", tt.s, tt.length, got, tt.want)
			}
		})
	}
}
