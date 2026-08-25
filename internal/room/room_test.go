package room

import (
	"testing"
)

func TestManagerMatchReadyAndDeal(t *testing.T) {
	m := NewManager(10, nil)
	var created *Room
	for uid := uint64(1); uid <= 3; uid++ {
		room, err := m.Match(uid, "P", 1)
		if err != nil {
			t.Fatalf("match %d: %v", uid, err)
		}
		if room != nil {
			created = room
		}
	}
	if created == nil || created.State != StateWaiting {
		t.Fatalf("room not created: %#v", created)
	}
	for uid := uint64(1); uid <= 3; uid++ {
		dealt, err := m.Ready(uid)
		if err != nil {
			t.Fatalf("ready %d: %v", uid, err)
		}
		if uid < 3 && dealt != nil {
			t.Fatalf("dealt before all players ready: %#v", dealt)
		}
	}
	for uid := uint64(1); uid <= 3; uid++ {
		state, err := m.Reconnect(uid)
		if err != nil {
			t.Fatalf("reconnect %d: %v", uid, err)
		}
		if len(state.HandCards) != 17 || state.State != StateCalling {
			t.Fatalf("unexpected state for %d: hand=%d state=%v", uid, len(state.HandCards), state.State)
		}
	}
}

func TestRoomCallPlayAndInvalidPass(t *testing.T) {
	m := NewManager(10, nil)
	for uid := uint64(1); uid <= 3; uid++ {
		if _, err := m.Match(uid, "P", 1); err != nil {
			t.Fatal(err)
		}
	}
	for uid := uint64(1); uid <= 3; uid++ {
		if _, err := m.Ready(uid); err != nil {
			t.Fatal(err)
		}
	}
	for uid := uint64(1); uid <= 3; uid++ {
		if _, err := m.CallLandlord(uid, 0); err != nil {
			t.Fatal(err)
		}
	}
	state, err := m.Reconnect(1)
	if err != nil || state.State != StatePlaying {
		t.Fatalf("calling did not start play: %#v %v", state, err)
	}
	if _, err := m.Pass(1); err == nil {
		t.Fatal("expected pass without last play to be rejected")
	}
}

func TestManagerRejectsDuplicateMatch(t *testing.T) {
	m := NewManager(10, nil)
	if _, err := m.Match(1, "P", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Match(1, "P", 1); err != ErrAlreadyInMatch {
		t.Fatalf("duplicate match error = %v, want %v", err, ErrAlreadyInMatch)
	}
}
