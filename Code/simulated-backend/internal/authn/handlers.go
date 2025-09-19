package authn

import (
	"fmt"
	"net/http"
	"time"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/util"
	"github.com/labstack/echo/v4"
	"golang.org/x/oauth2"
)

func (ac *AuthnController) HandleLoginRequest(c echo.Context) error {
	// generate state
	state := ac.generateState()

	// generate code verifier and challenge
	codeVerifier := ac.generateCodeVerifier()
	codeChallenge := ac.generateCodeChallenge(codeVerifier)

	// store the state
	expiration := time.Now().Add(100 * 24 * time.Hour)
	stateCookie := http.Cookie{Name: "oauthstate", Value: state, Expires: expiration}
	c.SetCookie(&stateCookie)

	// store the code verifier
	verifierCookie := http.Cookie{Name: "code_verifier", Value: codeVerifier, Expires: expiration}
	c.SetCookie(&verifierCookie)

	// redirect to the auth url
	url := ac.OAuthConfig.AuthCodeURL(state, oauth2.SetAuthURLParam("code_challenge", codeChallenge), oauth2.SetAuthURLParam("code_challenge_method", "S256"))
	return c.Redirect(http.StatusTemporaryRedirect, url)
}

func (ac *AuthnController) HandleOAuthCallback(c echo.Context) error {
	// verify the state
	state, err := c.Cookie("oauthstate")
	if err != nil {
		util.BadRequestErrorHandling(c, fmt.Errorf("error during auth: %s", err.Error())) // TODO: what is the error type?
		return err
	}

	if state.Value != c.QueryParam("state") {
		util.BadRequestErrorHandling(c, fmt.Errorf("invalid auth state")) // TODO: what is the error type?
		return err
	}

	// get the code verifier
	codeVerifier, err := c.Cookie("code_verifier")
	if err != nil {
		util.BadRequestErrorHandling(c, fmt.Errorf("error during auth: %s", err.Error())) // TODO: what is the error type?
		return err
	}

	// get the user data
	code := c.QueryParam("code")
	userData, err := ac.getUserData(code, codeVerifier.Value)
	if err != nil {
		util.BadRequestErrorHandling(c, fmt.Errorf("error during auth: %s", err.Error())) // TODO: what is the error type?
		return err
	}
	c.JSON(http.StatusOK, userData.AccessToken)
	return nil

}
