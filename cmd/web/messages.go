package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sumit-poudel/astral/internal/db"
	"github.com/sumit-poudel/astral/internal/soc"
)

const maxMessageLength = 2000

func (app *application) saveMessage(ctx context.Context, from int32, toHandle string, message string) (soc.SavedMessage, error) {
	if from <= 0 {
		return soc.SavedMessage{}, errors.New("invalid user id")
	}

	toHandle = strings.TrimSpace(toHandle)
	if toHandle == "" {
		return soc.SavedMessage{}, errors.New("recipient handle cannot be empty")
	}

	message = strings.TrimSpace(message)
	if message == "" {
		return soc.SavedMessage{}, errors.New("message cannot be empty")
	}
	if utf8.RuneCountInString(message) > maxMessageLength {
		return soc.SavedMessage{}, fmt.Errorf("message exceeds %d characters", maxMessageLength)
	}

	tx, err := app.pgxPool.Begin(ctx)
	if err != nil {
		return soc.SavedMessage{}, err
	}
	defer tx.Rollback(ctx)

	qtx := app.queries.WithTx(tx)

	recipient, err := qtx.FetchUserByHandle(ctx, toHandle)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return soc.SavedMessage{}, fmt.Errorf("recipient %q not found", toHandle)
		}
		return soc.SavedMessage{}, err
	}
	if from == recipient.Uid {
		return soc.SavedMessage{}, errors.New("cannot message yourself")
	}

	dmKey := roomKey(from, recipient.Uid)
	roomID, err := qtx.GetOrCreateDMRoom(ctx, pgtype.Text{String: dmKey, Valid: true})
	if err != nil {
		return soc.SavedMessage{}, err
	}

	for _, uid := range []int32{from, recipient.Uid} {
		if err := qtx.AddRoomParticipant(ctx, db.AddRoomParticipantParams{
			Roomid: roomID,
			Uid:    uid,
		}); err != nil {
			return soc.SavedMessage{}, err
		}
	}

	msg, err := qtx.InsertConversationMessage(ctx, db.InsertConversationMessageParams{
		Roomid:  roomID,
		Uid:     from,
		Message: message,
	})
	if err != nil {
		return soc.SavedMessage{}, err
	}

	if err := qtx.UpdateRoomLastMessage(ctx, db.UpdateRoomLastMessageParams{
		Roomid:        roomID,
		LastMessageAt: msg.CreatedAt,
	}); err != nil {
		return soc.SavedMessage{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return soc.SavedMessage{}, err
	}

	return soc.SavedMessage{
		From:      from,
		ToUid:     recipient.Uid,
		ToHandle:  recipient.Handle,
		RoomID:    roomID,
		MessageID: msg.Messageid,
		Message:   msg.Message,
		CreatedAt: msg.CreatedAt.Time,
	}, nil
}
