package profile

import (
	"encoding/base64"
	"errors"
	"strings"

	"github.com/a1i6ek/id/internal/http/signedin"
	"github.com/google/uuid"

	"github.com/a1i6ek/id/internal/http/respond"
	"github.com/a1i6ek/id/internal/http/validate"
	"github.com/a1i6ek/id/internal/model"
)

func (r *profileRequest) validate() error {
	r.FirstName = strings.TrimSpace(r.FirstName)
	r.LastName = strings.TrimSpace(r.LastName)
	return validate.Struct(r)
}

func (r *emailRequest) validate() error {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	return validate.Struct(r)
}

func (r *passwordRequest) validate() error {
	if err := validate.Struct(r); err != nil {
		return err
	}

	return signedin.CheckPassword(r.NewPassword)
}

func (r *deleteRequest) validate() error {
	return validate.Struct(r)
}

// avatar is the picture in the request, checked by what its bytes are.
func (r *avatarRequest) avatar() (model.UserAvatar, error) {
	data, err := base64.StdEncoding.DecodeString(r.Data)
	if err != nil || len(data) == 0 {
		return model.UserAvatar{}, respond.InvalidBody.Fault(nil)
	}

	avatar, err := model.NewUserAvatar(uuid.Nil, data)
	switch {
	case errors.Is(err, model.ErrLogoTooLarge):
		return model.UserAvatar{}, avatarTooLarge.Fault(nil)
	case errors.Is(err, model.ErrLogoType):
		return model.UserAvatar{}, avatarType.Fault(nil)
	case errors.Is(err, model.ErrLogoDimension):
		return model.UserAvatar{}, avatarDimension.Fault(nil)
	case err != nil:
		return model.UserAvatar{}, err
	}

	return avatar, nil
}
