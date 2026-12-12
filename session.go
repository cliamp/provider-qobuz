package main

import (
	"context"

	"fmt"

	"net/url"

	"github.com/cliamp/provider-qobuz/applog"

	"github.com/cliamp/provider-qobuz/playlist"
	cliamp "github.com/cliamp/provider-qobuz/sdk"
)

// oauthResult holds the data captured from a Qobuz OAuth redirect.
type oauthResult struct {
	Token  string
	UserID string
	Code   string
}

// newClientSilent builds an authenticated client for the API at baseURL from
// stored credentials only. It never opens a browser; if no usable credentials
// exist it returns an error.
func newClientSilent(ctx context.Context, baseURL string) (*client, error) {
	creds, err := credsFile.Load()
	if err != nil {
		return nil, fmt.Errorf("qobuz: no stored credentials: %w (%v)", playlist.ErrNeedsAuth, err)
	}
	if creds.AppID == "" || creds.UserAuthToken == "" {
		return nil, fmt.Errorf("qobuz: incomplete stored credentials: %w", playlist.ErrNeedsAuth)
	}

	c := newClient(creds.AppID, creds.Secrets)
	c.baseURL = baseURL
	c.secret = creds.Secret
	c.uat = creds.UserAuthToken
	c.userID = creds.UserID
	c.label = creds.Label

	if err := c.authWithToken(ctx, creds.UserID, creds.UserAuthToken); err != nil {
		return nil, fmt.Errorf("qobuz: stored token rejected: %w", err)
	}
	if c.secret == "" {
		if err := c.validateSecret(ctx); err != nil {
			return nil, err
		}
	}
	// Re-persist in case the validated secret or label changed.
	_ = credsFile.Save(credsFromClient(c, creds.PrivateKey))
	return c, nil
}

func newClientInteractive(ctx context.Context) (*client, error) {
	cset := settings{}
	if err := cliamp.Call("config", nil, &cset); err != nil {
		return nil, err
	}
	appID := cset["app_id"]
	privateKey := cset["private_key"]
	secret := cset["app_secret"]
	for key, dst := range map[string]*string{"private_key": &privateKey, "app_secret": &secret} {
		var v string
		if err := cliamp.Call("credentials.get", map[string]string{"key": key}, &v); err != nil {
			return nil, err
		}
		if v != "" {
			*dst = v
		}
	}
	c := newClient(appID, []string{secret})

	// OAuth first: the secret-validation probe (track/getFileUrl) is an
	// authenticated endpoint and fails without a user_auth_token, so the
	// browser sign-in must complete before validateSecret runs.
	result, err := captureOAuthRedirect(ctx, appID)
	if err != nil {
		return nil, err
	}
	if err := c.loginWithOAuth(ctx, result, privateKey); err != nil {
		return nil, fmt.Errorf("qobuz: OAuth login: %w", err)
	}

	if err := c.validateSecret(ctx); err != nil {
		return nil, err
	}

	if err := credsFile.Save(credsFromClient(c, privateKey)); err != nil {
		applog.UserError("qobuz: failed to save credentials: %v", err)
	}
	return c, nil
}

func credsFromClient(c *client, privateKey string) *storedCreds {
	return &storedCreds{
		AppID:         c.appID,
		Secrets:       c.secrets,
		Secret:        c.secret,
		PrivateKey:    privateKey,
		UserAuthToken: c.uat,
		UserID:        c.userID,
		Label:         c.label,
	}
}

func parseQueryParams(params url.Values) oauthResult {
	var res oauthResult
	if t := params.Get("user_auth_token"); t != "" {
		res.Token = t
	}
	if t := params.Get("token"); t != "" && res.Token == "" {
		res.Token = t
	}
	if uid := params.Get("user_id"); uid != "" {
		res.UserID = uid
	}
	if code := params.Get("code_autorisation"); code != "" { // French spelling, Qobuz's actual param
		res.Code = code
	}
	if code := params.Get("code"); code != "" && res.Code == "" {
		res.Code = code
	}
	return res
}

func captureOAuthRedirect(ctx context.Context, appID string) (oauthResult, error) {
	var values url.Values
	err := cliamp.Call("browser.oauth", map[string]string{"url": "https://www.qobuz.com/signin/oauth?ext_app_id=" + url.QueryEscape(appID), "parameter": "redirect_url"}, &values)
	return parseQueryParams(values), err
}
