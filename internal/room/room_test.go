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
		if len(state.HandCards) != 17 || state.State != StateCalling || len(state.Seats) != 3 {
			t.Fatalf("unexpected state for %d: hand=%d state=%v seats=%d", uid, len(state.HandCards), state.State, len(state.Seats))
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

func TestRoomScoresStartAtTenThousandAndSettle(t *testing.T) {
	m := NewManager(10, nil)
	var room *Room
	for uid := uint64(1); uid <= 3; uid++ {
		created, err := m.Match(uid, "P", 1)
		if err != nil {
			t.Fatal(err)
		}
		if created != nil {
			room = created
		}
	}
	players := room.SnapshotPlayers()
	for _, player := range players {
		if player.Score != 10000 {
			t.Fatalf("player %d score = %d, want 10000", player.UID, player.Score)
		}
	}

	room.LandlordSeat = 0
	settlement := room.finishGameLocked(room.Players[0].UID)
	if settlement.ScoreDelta[0] != 20 || settlement.ScoreDelta[1] != -10 || settlement.ScoreDelta[2] != -10 {
		t.Fatalf("score delta = %v, want [20 -10 -10]", settlement.ScoreDelta)
	}
	players = room.SnapshotPlayers()
	if players[0].Score != 10020 || players[1].Score != 9990 || players[2].Score != 9990 {
		t.Fatalf("scores after settlement = %#v", players)
	}
}

func TestRoomFarmersShareLandlordLoss(t *testing.T) {
	m := NewManager(10, nil)
	var room *Room
	for uid := uint64(1); uid <= 3; uid++ {
		created, err := m.Match(uid, "P", 1)
		if err != nil {
			t.Fatal(err)
		}
		if created != nil {
			room = created
		}
	}

	room.LandlordSeat = 0
	settlement := room.finishGameLocked(room.Players[1].UID)
	want := []int{-20, 10, 10}
	for seat, delta := range want {
		if settlement.ScoreDelta[seat] != delta {
			t.Fatalf("score delta[%d] = %d, want %d; all=%v", seat, settlement.ScoreDelta[seat], delta, settlement.ScoreDelta)
		}
	}
	players := room.SnapshotPlayers()
	if players[0].Score != 9980 || players[1].Score != 10010 || players[2].Score != 10010 {
		t.Fatalf("scores after landlord loss = %#v", players)
	}
}

func TestManagerCanLeaveAfterGameOver(t *testing.T) {
	m := NewManager(10, nil)
	var room *Room
	for uid := uint64(1); uid <= 3; uid++ {
		created, err := m.Match(uid, "P", 1)
		if err != nil {
			t.Fatal(err)
		}
		if created != nil {
			room = created
		}
	}
	room.State = StateOver
	if err := m.Cancel(1); err != nil {
		t.Fatalf("leave over room: %v", err)
	}
	if _, _, err := m.playerRoom(1); err != ErrNotInRoom {
		t.Fatalf("player room after leave = %v, want ErrNotInRoom", err)
	}
}

func TestManagerReconnectAfterGameOverClearsFinishedRoom(t *testing.T) {
	m := NewManager(10, nil)
	var room *Room
	for uid := uint64(1); uid <= 3; uid++ {
		created, err := m.Match(uid, "P", 1)
		if err != nil {
			t.Fatal(err)
		}
		if created != nil {
			room = created
		}
	}
	room.State = StateOver

	if _, err := m.Reconnect(1); err != ErrNotInRoom {
		t.Fatalf("reconnect after over = %v, want ErrNotInRoom", err)
	}
	for uid := uint64(1); uid <= 3; uid++ {
		if _, _, err := m.playerRoom(uid); err != ErrNotInRoom {
			t.Fatalf("player %d room after finished reconnect = %v, want ErrNotInRoom", uid, err)
		}
	}
}

func TestManagerCanMatchAgainAfterGameOverReconnect(t *testing.T) {
	m := NewManager(10, nil)
	var oldRoom *Room
	for uid := uint64(1); uid <= 3; uid++ {
		created, err := m.Match(uid, "P", 1)
		if err != nil {
			t.Fatal(err)
		}
		if created != nil {
			oldRoom = created
		}
	}
	oldRoom.State = StateOver
	if _, err := m.Reconnect(1); err != ErrNotInRoom {
		t.Fatalf("reconnect after over = %v, want ErrNotInRoom", err)
	}

	for uid := uint64(1); uid <= 3; uid++ {
		if _, err := m.Match(uid, "P", 1); err != nil {
			t.Fatalf("rematch %d after over: %v", uid, err)
		}
	}
}

func TestManagerReconnectClearsQueuedPlayer(t *testing.T) {
	m := NewManager(10, nil)
	if room, err := m.Match(1, "test01", 1); err != nil || room != nil {
		t.Fatalf("first match room=%#v err=%v, want queued", room, err)
	}

	if _, err := m.Reconnect(1); err != ErrNotInRoom {
		t.Fatalf("reconnect while queued = %v, want ErrNotInRoom", err)
	}
	if _, err := m.Match(1, "test01", 1); err != nil {
		t.Fatalf("match after queued reconnect: %v", err)
	}
}
