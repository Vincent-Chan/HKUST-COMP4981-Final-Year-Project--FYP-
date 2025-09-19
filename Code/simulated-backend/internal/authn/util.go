package authn

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/microsoft"
)

type AuthnController struct {
	Group       *echo.Group
	OAuthConfig *oauth2.Config
}

func NewAuthnController(base util.Group, oauth *config.OAuthConfig) *AuthnController {
	ac := &AuthnController{OAuthConfig: &oauth2.Config{
		ClientID:     oauth.ClientID,
		ClientSecret: oauth.ClientSecret,
		RedirectURL:  oauth.RedirectURL,
		Endpoint:     microsoft.AzureADEndpoint(oauth.TenantID),
		Scopes:       oauth.Scopes,
	}}
	ac.RegisterRoutes(base)
	return ac
}

func (ac *AuthnController) generateState() string {
	b := make([]byte, 16)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)

	return state
}

func (ac *AuthnController) generateCodeVerifier() string {
	buf := make([]byte, 32)
	rand.Read(buf)

	return hex.EncodeToString(buf)
}

func (ac *AuthnController) generateCodeChallenge(codeVerifier string) string {
	sha2 := sha256.New()
	io.WriteString(sha2, codeVerifier)
	return base64.RawURLEncoding.EncodeToString(sha2.Sum(nil))
}

func (ac *AuthnController) getUserData(code string, codeVerifier string) (*oauth2.Token, error) {
	//
	token, err := ac.OAuthConfig.Exchange(context.Background(), code, oauth2.SetAuthURLParam("code_verifier", codeVerifier))
	if err != nil {
		return nil, err
	}

	return token, nil
}
