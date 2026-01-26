package utils

import (
	"context"
	"shoturl/config"

	oidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

var Oauth2Config oauth2.Config
var Verifier *oidc.IDTokenVerifier

func InitOIDC(ctx context.Context) error {
	provider, err := oidc.NewProvider(ctx, config.Cfg.OIDC.Provider)
	if err != nil {
		return err
	}
	Oauth2Config = oauth2.Config{
		ClientID:     config.Cfg.OIDC.ClientID,
		ClientSecret: config.Cfg.OIDC.ClientSecret,
		RedirectURL:  config.Cfg.OIDC.RedirectURL,

		// Discovery returns the OAuth2 endpoints.
		Endpoint: provider.Endpoint(),

		// "openid" is a required scope for OpenID Connect flows.
		Scopes: []string{oidc.ScopeOpenID, "profile", "email"},
	}
	Verifier = provider.Verifier(&oidc.Config{
		ClientID: Oauth2Config.ClientID,
	})
	return nil
}
