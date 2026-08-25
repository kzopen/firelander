package room

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/fireland/game/internal/db"
)

type SQLSettlementSink struct {
	DB *sql.DB
}

func (s *SQLSettlementSink) Save(ctx context.Context, settlement Settlement) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("mysql unavailable")
	}
	settleJSON, err := json.Marshal(settlement)
	if err != nil {
		return fmt.Errorf("marshal settlement: %w", err)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin settlement transaction: %w", err)
	}
	defer tx.Rollback()
	now := db.UnixSeconds(time.Now())
	result, err := tx.ExecContext(ctx, `INSERT INTO room_record (room_id, mode, player_cnt, landlord_uid, winner_uid, base_score, bomb_count, mult, settle_json, start_time, end_time, created_at, updated_at, is_deleted) VALUES (?, ?, 3, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`, settlement.RoomID, settlement.Mode, settlement.LandlordUID, settlement.WinnerUID, settlement.BaseScore, settlement.BombCount, settlement.Mult, settleJSON, db.UnixSeconds(settlement.StartedAt), db.UnixSeconds(settlement.EndedAt), now, now)
	if err != nil {
		return fmt.Errorf("insert room record: %w", err)
	}
	recordID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("read room record id: %w", err)
	}
	for _, action := range settlement.Actions {
		cards := make([]string, len(action.Cards))
		for i, card := range action.Cards {
			cards[i] = strconv.Itoa(card)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO play_log (record_id, round, seat, uid, action, cards, created_at, updated_at, is_deleted) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0)`, recordID, action.Round, action.Seat, action.UID, action.Type, strings.Join(cards, ","), now, now); err != nil {
			return fmt.Errorf("insert play log: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit settlement transaction: %w", err)
	}
	return nil
}
