package backup

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

type credentials struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RefreshToken string `json:"refresh_token"`
	Workbook     string `json:"workbook"`
}

func (c credentials) config() *oauth2.Config {
	return &oauth2.Config{ClientID: c.ClientID, ClientSecret: c.ClientSecret,
		Scopes:   []string{"https://www.googleapis.com/auth/drive.file"},
		Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams}}
}

func authorize(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	config.RedirectURL = "http://" + listener.Addr().String() + "/callback"
	state, verifier := rand.Text(), oauth2.GenerateVerifier()
	codes := make(chan string, 1)
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/callback" || q.Get("state") != state {
			http.Error(w, "Invalid callback", 400)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintln(w, "Return to the Workout Buddy terminal to check setup. You may close this tab.")
		select {
		case codes <- q.Get("code"):
		default:
		}
	})}
	go srv.Serve(listener)
	defer srv.Close()
	fmt.Println("Open this link on this computer and select the account that should own the backup:")
	fmt.Println(config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"), oauth2.S256ChallengeOption(verifier)))
	select {
	case <-ctx.Done():
		return nil, errors.New("Google sign-in timed out")
	case code := <-codes:
		if code == "" {
			return nil, errors.New("Google sign-in cancelled")
		}
		token, err := config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
		if err != nil || token.RefreshToken == "" {
			return nil, errors.New("Google authorization failed or no refresh token received")
		}
		return token, nil
	}
}

func read(path string) (credentials, error) {
	var c credentials
	info, err := os.Stat(path)
	if err != nil {
		return c, err
	}
	if info.Mode().Perm()&0077 != 0 {
		return c, errors.New("restrict backup credentials with chmod 600")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if json.Unmarshal(data, &c) != nil || !regexp.MustCompile("^[a-zA-Z0-9_-]+$").MatchString(c.Workbook) || c.ClientID == "" || c.ClientSecret == "" || c.RefreshToken == "" {
		return c, errors.New("invalid Sheets credentials")
	}
	return c, nil
}

func save(path string, c credentials) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".sheets-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(c)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func Setup(clientFile, path string) error {
	if path == "" || !filepath.IsAbs(path) {
		return errors.New("set SHEETS_CONFIG to an absolute path outside the repository")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	old, err := read(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var desktop struct{ Installed credentials }
	data, err := os.ReadFile(clientFile)
	if err != nil {
		return err
	}
	if json.Unmarshal(data, &desktop) != nil || desktop.Installed.ClientID == "" || desktop.Installed.ClientSecret == "" {
		return errors.New("expected a Google Desktop OAuth client JSON file")
	}
	c := desktop.Installed
	c.Workbook = old.Workbook
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	config := c.config()
	tok, err := authorize(ctx, config)
	if err != nil {
		return err
	}
	c.RefreshToken = tok.RefreshToken
	api := client{http: config.Client(ctx, tok), url: endpoint}
	if c.Workbook == "" {
		c.Workbook, err = api.create(ctx)
	} else {
		err = api.call(ctx, "/"+c.Workbook+"?fields=spreadsheetId", nil, nil)
	}
	if err != nil {
		return err
	}
	fmt.Println("Workbook: https://docs.google.com/spreadsheets/d/" + c.Workbook + "/edit")
	return save(path, c)
}

func New(ctx context.Context, pool *pgxpool.Pool, path string) *Worker {
	if path == "" {
		return nil
	}
	c, err := read(path)
	if err != nil {
		return &Worker{message: "Sheets configuration unavailable"}
	}
	authCtx := context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: 30 * time.Second})
	httpClient := c.config().Client(authCtx, &oauth2.Token{RefreshToken: c.RefreshToken})
	httpClient.Timeout = 40 * time.Second
	return &Worker{pool: pool, id: c.Workbook, remote: client{httpClient, endpoint}, message: "Sheets backup starting"}
}
