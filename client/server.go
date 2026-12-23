package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

const secretKey = "session"

// SignedOut tells the page that the server no longer takes this device's token.
var SignedOut = mygo.NewEvent[bool]("signed-out")

type secrets interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte, options ...mygo.SecretOptions) error
}

// session is all the app keeps, in the system's credential store. The token
// never reaches the page.
type session struct {
	Address string `json:"address"`
	Token   string `json:"token,omitempty"`
	Device  string `json:"device,omitempty"`
}

// Server is the Pauta server the app is connected to.
type Server struct {
	secrets   secrets
	signedOut func()
	http      *http.Client

	mu        sync.Mutex
	session   session
	challenge string
	setup     string
	picked    map[string]string
}

func newServer(store secrets) *Server {
	return &Server{
		secrets: store,
		http: &http.Client{
			Timeout: 30 * time.Second,
			// The API doesn't redirect, and following one could take the token elsewhere.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Status is where the app left off.
type Status struct {
	Address  string `json:"address"`
	LoggedIn bool   `json:"loggedIn"`
}

// Status reads what the last run kept.
func (s *Server) Status() (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session.Address == "" {
		data, err := s.secrets.Get(secretKey)
		switch {
		case errors.Is(err, mygo.ErrSecretNotFound):
		case err != nil:
			log.Println("reading the credential store:", err)
		default:
			if err := json.Unmarshal(data, &s.session); err != nil {
				log.Println("reading the session:", err)
			}
		}
	}

	return Status{Address: s.session.Address, LoggedIn: s.session.Token != ""}, nil
}

// Realtime is where the page opens its WebSocket.
type Realtime struct {
	Key string `json:"key"`
	URL string `json:"url"`
}

// Info is what a server says of itself before any login.
type Info struct {
	Product  string   `json:"product"`
	Name     string   `json:"name"`
	Realtime Realtime `json:"realtime"`
}

// Connect checks that a Pauta server answers at the address, and keeps it.
func (s *Server) Connect(ctx context.Context, address string) (Info, error) {
	base, err := normalize(address)
	if err != nil {
		return Info{}, err
	}
	info, err := s.info(ctx, base)
	if err != nil {
		return Info{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session.Address != base {
		s.session = session{Address: base}
		s.save()
	}

	return info, nil
}

// Info asks the connected server again, for its name and realtime address.
func (s *Server) Info(ctx context.Context) (Info, error) {
	return s.info(ctx, s.current().Address)
}

func (s *Server) info(ctx context.Context, base string) (Info, error) {
	var info Info
	err := s.do(ctx, base, "", http.MethodGet, "/server", nil, &info)
	if status := (*statusError)(nil); errors.As(err, &status) || err == nil && info.Product != "pauta" {
		return Info{}, errors.New("Não há um servidor do Pauta neste endereço.")
	}

	return info, err
}

// Login says what is left to do: create a password for NewPasswordFor, or
// confirm it's them by one of Methods. With neither, they are in.
type Login struct {
	Methods        []string `json:"methods"`
	NewPasswordFor string   `json:"newPasswordFor"`
}

type issued struct {
	Token     string   `json:"token"`
	Device    string   `json:"device"`
	Challenge string   `json:"challenge"`
	Methods   []string `json:"methods"`
	Setup     string   `json:"setup"`
	Email     string   `json:"email"`
}

// Login checks the password.
func (s *Server) Login(ctx context.Context, email, password string) (Login, error) {
	return s.logIn(ctx, http.MethodPost, "/tokens",
		map[string]string{"email": email, "password": password, "device": s.current().Device, "name": deviceName()})
}

// LoginWithCode uses the access code that the company e-mailed.
func (s *Server) LoginWithCode(ctx context.Context, code string) (Login, error) {
	return s.logIn(ctx, http.MethodPost, "/codes", map[string]string{"code": code, "device": s.current().Device, "name": deviceName()})
}

// CreatePassword finishes the first login with an access code.
func (s *Server) CreatePassword(ctx context.Context, password, repeated string) (Login, error) {
	s.mu.Lock()
	setup := s.setup
	s.mu.Unlock()

	return s.logIn(ctx, http.MethodPut, "/codes/password",
		map[string]string{"setup": setup, "password": password, "password_confirmation": repeated})
}

func (s *Server) logIn(ctx context.Context, method, path string, body any) (Login, error) {
	var res issued
	if err := s.do(ctx, s.current().Address, "", method, path, body, &res); err != nil {
		return Login{}, err
	}
	s.keep(res)

	return Login{Methods: res.Methods, NewPasswordFor: res.Email}, nil
}

func deviceName() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "Pauta"
	}

	return name
}

// Confirm answers the second step.
func (s *Server) Confirm(ctx context.Context, method, code string) error {
	var res issued
	if err := s.do(ctx, s.current().Address, "", http.MethodPut, "/challenges",
		map[string]string{"challenge": s.pending(), "method": method, "code": code}, &res); err != nil {
		return err
	}
	s.keep(res)

	return nil
}

// Resend e-mails another code.
func (s *Server) Resend(ctx context.Context) error {
	return s.do(ctx, s.current().Address, "", http.MethodPost, "/challenges/code", map[string]string{"challenge": s.pending()}, nil)
}

// Logout ends this device's login. Offline, the device still forgets it.
func (s *Server) Logout(ctx context.Context) error {
	err := s.call(ctx, http.MethodDelete, "/tokens/current", nil, nil)
	if err != nil {
		log.Println("revoking the token:", err)
	}
	s.forget(s.current().Token)

	return nil
}

// Me is who is logged in, and their workspaces.
type Me struct {
	User       User        `json:"user"`
	Workspaces []Workspace `json:"workspaces"`
}

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Workspace struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Initials string `json:"initials"`
	Unread   int    `json:"unread"`
}

func (s *Server) Me(ctx context.Context) (Me, error) {
	return fetch[Me](s, ctx, http.MethodGet, "/workspaces", nil)
}

type Conversation struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Topic    string `json:"topic"`
	Private  bool   `json:"private"`
	Muted    bool   `json:"muted"`
	Archived bool   `json:"archived"`
	Unread   int    `json:"unread"`
	Mentions int    `json:"mentions"`
	Last     string `json:"last"`
	LastAt   string `json:"lastAt"`
}

type Person struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Initials string `json:"initials"`
}

// Inbox is a workspace's conversations and the people in them.
type Inbox struct {
	Conversations []Conversation  `json:"conversations"`
	People        []Person        `json:"people"`
	Can           map[string]bool `json:"can"`
}

func (s *Server) Inbox(ctx context.Context, workspace string) (Inbox, error) {
	return fetch[Inbox](s, ctx, http.MethodGet, "/w/"+url.PathEscape(workspace), nil)
}

type Message struct {
	ID          string       `json:"id"`
	UserID      string       `json:"userId"`
	ParentID    string       `json:"parentId"`
	TS          string       `json:"ts"`
	Text        string       `json:"text"`
	Edited      bool         `json:"edited"`
	Reactions   []Reaction   `json:"reactions"`
	Attachments []Attachment `json:"attachments"`
}

// Reaction is an emoji and the ids of who reacted with it.
type Reaction struct {
	Emoji string   `json:"emoji"`
	Users []string `json:"users"`
}

type Attachment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Kind string `json:"kind"`
}

// Messages is a stretch of a conversation, oldest first. Older is "0" at its start.
type Messages struct {
	Conversation Conversation `json:"conversation"`
	Messages     []Message    `json:"messages"`
	Older        string       `json:"older"`
}

// Messages returns the last messages, or everything since the one given.
func (s *Server) Messages(ctx context.Context, workspace, conversation, from string) (Messages, error) {
	return fetch[Messages](s, ctx, http.MethodGet, conversationPath(workspace, conversation)+"?from="+url.QueryEscape(from), nil)
}

// Send posts a message, in the thread of parent unless it is empty. The server
// takes a repeated clientID as the same message.
func (s *Server) Send(ctx context.Context, workspace, conversation, parent, body, clientID string, attachments []int64) error {
	var thread *int64
	if parent != "" {
		id, err := strconv.ParseInt(parent, 10, 64)
		if err != nil {
			return err
		}
		thread = &id
	}

	return s.call(ctx, http.MethodPost, conversationPath(workspace, conversation)+"/messages",
		map[string]any{"body": body, "parent_id": thread, "client_id": clientID, "attachment_ids": attachments}, nil)
}

// Edit changes the text of one's own message.
func (s *Server) Edit(ctx context.Context, workspace, message, body string) error {
	return s.call(ctx, http.MethodPatch, messagePath(workspace, message), map[string]string{"body": body}, nil)
}

// Delete takes one's own message away from everyone, with its thread.
func (s *Server) Delete(ctx context.Context, workspace, message string) error {
	return s.call(ctx, http.MethodDelete, messagePath(workspace, message), nil, nil)
}

// React adds a reaction, or takes it back.
func (s *Server) React(ctx context.Context, workspace, message, emoji string) error {
	return s.call(ctx, http.MethodPost, messagePath(workspace, message)+"/reactions", map[string]string{"emoji": emoji}, nil)
}

func (s *Server) MarkRead(ctx context.Context, workspace, conversation string) error {
	return s.call(ctx, http.MethodPost, conversationPath(workspace, conversation)+"/read", struct{}{}, nil)
}

// Grant lets the page's WebSocket into a private channel.
type Grant struct {
	Auth        string `json:"auth"`
	ChannelData string `json:"channel_data,omitempty"`
}

func (s *Server) Authorize(ctx context.Context, socketID, channel string) (Grant, error) {
	return fetch[Grant](s, ctx, http.MethodPost, "/broadcasting/auth", map[string]string{"socket_id": socketID, "channel_name": channel})
}

func conversationPath(workspace, conversation string) string {
	return "/w/" + url.PathEscape(workspace) + "/c/" + url.PathEscape(conversation)
}

func messagePath(workspace, message string) string {
	return "/w/" + url.PathEscape(workspace) + "/messages/" + url.PathEscape(message)
}

func (s *Server) current() session {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.session
}

func (s *Server) pending() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.challenge
}

func (s *Server) keep(res issued) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.challenge, s.setup = res.Challenge, res.Setup
	if res.Token != "" {
		s.session.Token, s.session.Device = res.Token, res.Device
		s.save()
	}
}

// forget drops the token, unless another login replaced it meanwhile.
func (s *Server) forget(token string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if token == "" || s.session.Token != token {
		return false
	}
	s.session.Token = ""
	s.save()

	return true
}

// save needs s.mu held. Without a credential store, as on a Linux with no
// keyring, the login lasts until the app closes.
func (s *Server) save() {
	data, err := json.Marshal(s.session)
	if err == nil {
		err = s.secrets.Set(secretKey, data)
	}
	if err != nil {
		log.Println("writing the credential store:", err)
	}
}

func (s *Server) call(ctx context.Context, method, path string, body, into any) error {
	current := s.current()
	err := s.do(ctx, current.Address, current.Token, method, path, body, into)
	if status := (*statusError)(nil); errors.As(err, &status) && status.code == http.StatusUnauthorized && s.forget(current.Token) {
		s.signedOut()
	}

	return err
}

func fetch[T any](s *Server, ctx context.Context, method, path string, body any) (T, error) {
	var into T
	err := s.call(ctx, method, path, body, &into)

	return into, err
}

type statusError struct {
	code    int
	message string
}

func (e *statusError) Error() string { return e.message }

func (s *Server) do(ctx context.Context, base, token, method, path string, body, into any) error {
	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+"/api/v1"+path, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := s.http.Do(req)
	if err != nil {
		log.Println(method, path, err)

		return errors.New("Não foi possível falar com o servidor. Confira o endereço e sua conexão.")
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return errors.New("A conexão caiu no meio da resposta. Tente de novo.")
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return &statusError{res.StatusCode, explain(res.StatusCode, data)}
	}
	if into == nil {
		return nil
	}
	if err := json.Unmarshal(data, into); err != nil {
		return &statusError{res.StatusCode, "O servidor respondeu algo inesperado."}
	}

	return nil
}

// explain takes the server's own words for what the person typed, which it writes for them.
func explain(code int, data []byte) string {
	var invalid struct {
		Errors map[string][]string `json:"errors"`
	}
	if code == http.StatusUnprocessableEntity && json.Unmarshal(data, &invalid) == nil {
		for _, messages := range invalid.Errors {
			if len(messages) > 0 {
				return messages[0]
			}
		}
	}
	var denied struct {
		Message string `json:"message"`
	}
	// The other two are the framework's own words, in English.
	if code == http.StatusForbidden && json.Unmarshal(data, &denied) == nil &&
		!slices.Contains([]string{"", "Forbidden", "This action is unauthorized."}, denied.Message) {
		return denied.Message
	}
	switch code {
	case http.StatusUnauthorized:
		return "Sua sessão terminou. Entre de novo."
	case http.StatusForbidden, http.StatusNotFound:
		return "Você não tem acesso a isto."
	case http.StatusTooManyRequests:
		return "Muitas tentativas. Aguarde um pouco."
	}

	return fmt.Sprintf("O servidor não conseguiu responder (erro %d).", code)
}

// normalize takes what people type, such as "chat.empresa.com.br/", and only
// allows plain http to this same machine.
func normalize(address string) (string, error) {
	invalid := errors.New("Digite o endereço do servidor, como chat.empresa.com.br.")
	address = strings.TrimSpace(address)
	if address == "" {
		return "", invalid
	}
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || strings.ContainsAny(u.Host, " ") {
		return "", invalid
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return "", errors.New("O endereço precisa começar com https://.")
	}

	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}
