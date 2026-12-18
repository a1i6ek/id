package phone

import (
	"context"
	"log/slog"
	"slices"

	"github.com/a1i6ek/id/internal/model"
)

// Development stands in for the channels while developing
// (config.Development): it offers those the panel turned on, as the Gateway
// does, sends nothing and logs that a code would have gone. Sign-in codes are
// then fixed, so nothing needs reading.
type Development struct {
	Store Store
	Log   *slog.Logger
}

func (d Development) Channels(ctx context.Context) ([]model.PhoneChannel, error) {
	settings, err := d.Store.PhoneSettings(ctx)
	if err != nil {
		return nil, err
	}
	return settings.Channels(), nil
}

func (d Development) Send(ctx context.Context, channel model.PhoneChannel, msg Message) error {
	channels, err := d.Channels(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(channels, channel) {
		return ErrUnavailable
	}
	d.Log.Info("development: a phone code was not sent", "channel", channel, "to", model.MaskPhone(msg.To), "code", msg.Code)
	return nil
}
