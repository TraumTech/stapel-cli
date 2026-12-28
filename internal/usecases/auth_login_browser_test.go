package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/TraumTech/paas-cli/internal/entities"
)

func TestBrowserLoginExecute_SavesCredential(t *testing.T) {
	ctrl := gomock.NewController(t)
	authorizer := NewMockBrowserAuthorizer(ctrl)
	sessions := NewMockSessionStore(ctrl)

	authorizer.EXPECT().Authorize(gomock.Any()).Return(oidcCredential(), nil)
	sessions.EXPECT().Save(gomock.Any(), *oidcCredential()).Return(nil)

	got, err := NewBrowserLogin(authorizer, sessions).Execute(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "user@example.com", got.Email)
}

func TestBrowserLoginExecute_AuthorizeError_SavesNothing(t *testing.T) {
	ctrl := gomock.NewController(t)
	authorizer := NewMockBrowserAuthorizer(ctrl)
	sessions := NewMockSessionStore(ctrl)

	authorizer.EXPECT().Authorize(gomock.Any()).Return(nil, entities.ErrAuthorizationDenied)

	_, err := NewBrowserLogin(authorizer, sessions).Execute(context.Background())

	assert.ErrorIs(t, err, entities.ErrAuthorizationDenied)
}

func TestBrowserLoginExecute_SaveError(t *testing.T) {
	ctrl := gomock.NewController(t)
	authorizer := NewMockBrowserAuthorizer(ctrl)
	sessions := NewMockSessionStore(ctrl)

	authorizer.EXPECT().Authorize(gomock.Any()).Return(oidcCredential(), nil)
	sessions.EXPECT().Save(gomock.Any(), *oidcCredential()).Return(errors.New("disk full"))

	_, err := NewBrowserLogin(authorizer, sessions).Execute(context.Background())

	assert.ErrorContains(t, err, "disk full")
}
