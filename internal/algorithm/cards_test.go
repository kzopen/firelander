package algorithm

import "testing"

func TestValidateCards(t *testing.T) {
	tests := []struct {
		name  string
		cards []int
		kind  HandKind
		ok    bool
	}{
		{name: "single", cards: []int{14}, kind: HandSingle, ok: true},
		{name: "pair", cards: []int{3, 3}, kind: HandPair, ok: true},
		{name: "bomb", cards: []int{7, 7, 7, 7}, kind: HandBomb, ok: true},
		{name: "rocket", cards: []int{52, 53}, kind: HandRocket, ok: true},
		{name: "duplicate card", cards: []int{10, 10, 10, 11}, kind: HandInvalid, ok: false},
		{name: "out of range", cards: []int{0}, kind: HandInvalid, ok: false},
		{name: "empty", cards: nil, kind: HandInvalid, ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateCards(tt.cards)
			if got.Valid != tt.ok || got.Kind != tt.kind {
				t.Fatalf("ValidateCards(%v) = %#v, want valid=%v kind=%v", tt.cards, got, tt.ok, tt.kind)
			}
		})
	}
}
