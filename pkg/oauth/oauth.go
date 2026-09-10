 /*
•	Google’s official endpoints above are the recommended ones (authorization on accounts.google.com/o/oauth2/v2/auth, token on oauth2.googleapis.com/token, userinfo via OIDC).
•	Facebook’s Graph is versioned; keep your URLs on the current version you target (shown here with v22.0).
*/

package oauth

import (
    "context"
    "encoding/json"
    "errors"
    "io"
    "net/http"
    "net/url"

    "golang.org/x/oauth2"
    "golang.org/x/oauth2/google"
    "github.com/slaghuis/YC-Identity/pkg/config"
)

type OAuthClients struct {
    Google   *oauth2.Config
    Facebook *oauth2.Config
}

func BuildOAuth(cfg config.Configurations) *OAuthClients {
    var googleCfg *oauth2.Config
    if cfg.OAuth.GoogleClientID != "" && cfg.OAuth.GoogleClientSecret != "" && cfg.OAuth.GoogleRedirectURL != "" {
        googleCfg = &oauth2.Config{
            ClientID:     cfg.OAuth.GoogleClientID,
            ClientSecret: cfg.OAuth.GoogleClientSecret,
            RedirectURL:  cfg.OAuth.GoogleRedirectURL,
            Scopes: []string{
                "openid", "email", "profile",
            },
            Endpoint: google.Endpoint, // uses accounts.google.com + oauth2.googleapis.com/token
        }
    }

    var fbCfg *oauth2.Config
    if cfg.OAuth.FacebookClientID != "" && cfg.OAuth.FacebookClientSecret != "" && cfg.OAuth.FacebookRedirectURL != "" {
        fbAuthURL := "https://www.facebook.com/v22.0/dialog/oauth"
        fbTokenURL := "https://graph.facebook.com/v22.0/oauth/access_token"
        fbCfg = &oauth2.Config{
            ClientID:     cfg.OAuth.FacebookClientID,
            ClientSecret: cfg.OAuth.FacebookClientSecret,
            RedirectURL:  cfg.OAuth.FacebookRedirectURL,
            Scopes:       []string{"public_profile", "email"},
            Endpoint: oauth2.Endpoint{
                AuthURL:  fbAuthURL,
                TokenURL: fbTokenURL,
            },
        }
    }

    return &OAuthClients{Google: googleCfg, Facebook: fbCfg}
}

func OauthConfigForProvider(oac *OAuthClients, provider string) (*oauth2.Config, error) {
    switch provider {
    case "google":
        if oac.Google == nil {
            return nil, errors.New("google oauth not configured")
        }
        return oac.Google, nil
    case "facebook":
        if oac.Facebook == nil {
            return nil, errors.New("facebook oauth not configured")
        }
        return oac.Facebook, nil
    default:
        return nil, errors.New("unknown provider")
    }
}

// Helpers to fetch userinfo

type OAuthUserInfo struct {
    ProviderUserID string
    Email          string
    EmailVerified  bool
    Name           string
    Picture        string
}

func FetchGoogleUserInfo(ctx context.Context, tok *oauth2.Token) (*OAuthUserInfo, error) {
    // Google OIDC userinfo endpoint
    u := "https://openidconnect.googleapis.com/v1/userinfo"
    req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
    req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var m struct {
        Sub           string `json:"sub"`
        Email         string `json:"email"`
        EmailVerified bool   `json:"email_verified"`
        Name          string `json:"name"`
        Picture       string `json:"picture"`
    }
    if err := jsonNewDecoder(resp.Body).Decode(&m); err != nil {
        return nil, err
    }
    return &OAuthUserInfo{
        ProviderUserID: m.Sub,
        Email:          m.Email,
        EmailVerified:  m.EmailVerified,
        Name:           m.Name,
        Picture:        m.Picture,
    }, nil
}

func FetchFacebookUserInfo(ctx context.Context, tok *oauth2.Token) (*OAuthUserInfo, error) {
    // Graph API: /me?fields=id,name,email,picture
    base, _ := url.Parse("https://graph.facebook.com/v22.0/me")
    q := base.Query()
    q.Set("fields", "id,name,email,picture")
    base.RawQuery = q.Encode()

    req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), nil)
    req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var m struct {
        ID      string `json:"id"`
        Name    string `json:"name"`
        Email   string `json:"email"`
        Picture struct {
            Data struct {
                Url string `json:"url"`
            } `json:"data"`
        } `json:"picture"`
    }
    if err := jsonNewDecoder(resp.Body).Decode(&m); err != nil {
        return nil, err
    }
    email := m.Email // may be empty if user has no email share
    return &OAuthUserInfo{
        ProviderUserID: m.ID,
        Email:          email,
        EmailVerified:  email != "",
        Name:           m.Name,
        Picture:        m.Picture.Data.Url,
    }, nil
}

func jsonNewDecoder(r io.Reader) *json.Decoder { return json.NewDecoder(r) }
