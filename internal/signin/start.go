package signin

import (
	"context"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/model"
)

// Start is one field's sign-in: whatever the person typed, an address or a
// number, and the channel picked for a number's code ("" for the first set
// up).
type Start struct {
	Request    string
	Identifier string
	Channel    model.PhoneChannel
}

// Started is the code sign-in that began: one of Code (an address) or
// Phone (a number), as Kind says.
type Started struct {
	Kind  model.IdentifierKind `json:"kind"`
	Code  *CodeChallenge       `json:"code,omitempty"`
	Phone *PhoneChallenge      `json:"phone,omitempty"`
}

// StartSignIn begins the emailed-code or the phone sign-in by what was
// typed (model.ParseIdentifier): each keeps its own rules, throttles and
// one code per resend wait, exactly as when started on its own.
func (s *Service) StartSignIn(ctx context.Context, start Start, client authreq.Client) (*Started, error) {
	kind, value, err := model.ParseIdentifier(start.Identifier)
	if err != nil {
		return nil, authreq.ErrIdentifierInvalid
	}

	if kind == model.IdentifierEmail {
		challenge, err := s.StartEmailSignIn(ctx, EmailStart{Request: start.Request, Email: value}, client)
		if err != nil {
			return nil, err
		}
		return &Started{Kind: kind, Code: challenge}, nil
	}

	channel := start.Channel
	if channel == "" {
		if channel, err = s.firstPhoneChannel(ctx); err != nil {
			return nil, err
		}
	}

	challenge, err := s.StartPhoneSignIn(ctx, PhoneStart{Request: start.Request, Phone: value, Channel: channel}, client)
	if err != nil {
		return nil, err
	}
	return &Started{Kind: kind, Phone: challenge}, nil
}

// firstPhoneChannel is the channel a number's code goes by when none was
// picked: the first the panel set up.
func (s *Service) firstPhoneChannel(ctx context.Context) (model.PhoneChannel, error) {
	if s.phone == nil {
		return "", authreq.ErrPhoneChannelUnavailable
	}
	channels, err := s.phone.Channels(ctx)
	if err != nil {
		return "", err
	}
	if len(channels) == 0 {
		return "", authreq.ErrPhoneChannelUnavailable
	}
	return channels[0], nil
}
