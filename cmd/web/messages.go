package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/sumit-poudel/astral/internal/db"
	"github.com/sumit-poudel/astral/internal/soc"
)

const maxMessageLength = 2000

func (app *application) saveMessage(ctx context.Context, from int32, toHandle, message string) (soc.SavedMessage, error) {
	var none soc.SavedMessage

	toHandle = strings.TrimSpace(toHandle)
	message = strings.TrimSpace(message)

	switch {
	case from <= 0:
		return none, errors.New("invalid user id")
	case toHandle == "":
		return none, errors.New("recipient handle cannot be empty")
	case message == "":
		return none, errors.New("message cannot be empty")
	case utf8.RuneCountInString(message) > maxMessageLength:
		return none, fmt.Errorf("message exceeds %d characters", maxMessageLength)
	}

	to, err := app.queries.FetchUserByHandle(ctx, toHandle)
	if errors.Is(err, pgx.ErrNoRows) {
		return none, fmt.Errorf("recipient %q not found", toHandle)
	}
	if err != nil {
		return none, fmt.Errorf("fetch recipient: %w", err)
	}
	if to.Uid == from {
		return none, errors.New("cannot message yourself")
	}

	msg, err := app.queries.SendDM(ctx, db.SendDMParams{
		DmKey:     roomKey(from, to.Uid),
		Sender:    from,
		Recipient: to.Uid,
		Message:   message,
	})
	if err != nil {
		return none, fmt.Errorf("send dm: %w", err)
	}

	return soc.SavedMessage{
		From:      from,
		ToUid:     to.Uid,
		ToHandle:  to.Handle,
		RoomID:    msg.Roomid,
		MessageID: msg.Messageid,
		Message:   msg.Message,
		CreatedAt: msg.CreatedAt.Time,
	}, nil
}
