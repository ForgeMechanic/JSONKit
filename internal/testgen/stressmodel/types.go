package stressmodel

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/netip"
	neturl "net/url"
	"strings"
	"time"
)

type Root struct {
	Meta             Meta                             `json:"meta"`
	Users            []User                           `json:"users,omitempty"`
	Settings         Settings                         `json:"settings,omitempty"`
	Groups           []Group                          `json:"groups,omitempty"`
	Projects         map[string]Project               `json:"projects,omitempty"`
	Artifacts        []Artifact                       `json:"artifacts,omitempty"`
	Metrics          map[string][]MetricPoint         `json:"metrics,omitempty"`
	Edges            []Edge                           `json:"edges,omitempty"`
	Index            []IndexRow                       `json:"index,omitempty"`
	RawEnvelope      json.RawMessage                  `json:"rawEnvelope,omitempty"`
	ProjectFanout    map[string][]map[string]Project  `json:"projectFanout,omitempty"`
	ProjectFanoutPtr map[string][]map[string]*Project `json:"projectFanoutPtr,omitempty"`
}

type Meta struct {
	Seed      int64     `json:"seed"`
	Tier      string    `json:"tier"`
	CreatedAt time.Time `json:"createdAt"`
	Version   string    `json:"version"`
}

type User struct {
	ID          string                 `json:"id"`
	Name        LocalizedString        `json:"name"`
	Email       string                 `json:"email"`
	PrimaryURL  URL                    `json:"primaryUrl"`
	PrimaryIP   IP                     `json:"primaryIp"`
	Credential  Credential             `json:"credential"`
	Profile     Profile                `json:"profile"`
	Settings    map[string]json.Number `json:"settings,omitempty"`
	Quota       *big.Int               `json:"quota,omitempty"`
	RawProfile  json.RawMessage        `json:"rawProfile,omitempty"`
	Preferences json.RawMessage        `json:"preferences,omitempty"`
}

type Profile struct {
	Title       LocalizedString        `json:"title"`
	Timezone    string                 `json:"timezone"`
	Language    string                 `json:"language"`
	Bio         string                 `json:"bio,omitempty"`
	Labels      map[string]string      `json:"labels,omitempty"`
	NumericTags map[string]json.Number `json:"numericTags,omitempty"`
}

type Settings struct {
	Features  map[string]bool            `json:"features,omitempty"`
	Threshold json.Number                `json:"threshold,omitempty"`
	HardLimit *big.Int                   `json:"hardLimit,omitempty"`
	Blob      json.RawMessage            `json:"blob,omitempty"`
	Modes     []LocalizedString          `json:"modes,omitempty"`
	Raw       map[string]json.RawMessage `json:"raw,omitempty"`
}

type Group struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Members   []string        `json:"members,omitempty"`
	Subgroups []Group         `json:"subgroups,omitempty"`
	Extra     json.RawMessage `json:"extra,omitempty"`
}

type Project struct {
	ID          string                 `json:"id"`
	Name        LocalizedString        `json:"name"`
	Owner       string                 `json:"owner"`
	Active      bool                   `json:"active"`
	Endpoints   []URL                  `json:"endpoints,omitempty"`
	IPs         []IP                   `json:"ips,omitempty"`
	Budget      json.Number            `json:"budget,omitempty"`
	HardBudget  *big.Int               `json:"hardBudget,omitempty"`
	Artifacts   []Artifact             `json:"artifacts,omitempty"`
	RawConfig   json.RawMessage        `json:"rawConfig,omitempty"`
	MetricsHint map[string]json.Number `json:"metricsHint,omitempty"`
}

type Artifact struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Checksum string          `json:"checksum"`
	Size     json.Number     `json:"size"`
	Raw      json.RawMessage `json:"raw,omitempty"`
}

type MetricPoint struct {
	Timestamp time.Time         `json:"timestamp"`
	Value     json.Number       `json:"value"`
	Labels    map[string]string `json:"labels,omitempty"`
	Raw       json.RawMessage   `json:"raw,omitempty"`
}

type Edge struct {
	From   string      `json:"from"`
	To     string      `json:"to"`
	Weight json.Number `json:"weight"`
}

type IndexRow struct {
	Key      string          `json:"key"`
	Offset   *big.Int        `json:"offset,omitempty"`
	Active   bool            `json:"active"`
	Category string          `json:"category"`
	Raw      json.RawMessage `json:"raw,omitempty"`
}

type URL string

func (u URL) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(u))
}

func (u *URL) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == "" {
		*u = URL(raw)
		return nil
	}
	if _, err := neturl.ParseRequestURI(raw); err != nil {
		return fmt.Errorf("invalid URL %q: %w", raw, err)
	}
	*u = URL(raw)
	return nil
}

type IP string

func (ip IP) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(ip))
}

func (ip *IP) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == "" {
		*ip = IP(raw)
		return nil
	}
	if _, err := netip.ParseAddr(raw); err != nil {
		return fmt.Errorf("invalid IP %q: %w", raw, err)
	}
	*ip = IP(raw)
	return nil
}

type LocalizedString struct {
	single string
	table  map[string]string
}

func NewLocalizedSingle(v string) LocalizedString {
	return LocalizedString{single: v}
}

func NewLocalizedMap(m map[string]string) LocalizedString {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return LocalizedString{table: out}
}

func (l LocalizedString) IsSingle() bool {
	return l.table == nil
}

func (l LocalizedString) Single() string {
	return l.single
}

func (l LocalizedString) Table() map[string]string {
	if l.table == nil {
		return nil
	}
	out := make(map[string]string, len(l.table))
	for k, v := range l.table {
		out[k] = v
	}
	return out
}

func (l LocalizedString) MarshalJSON() ([]byte, error) {
	if l.table == nil {
		return json.Marshal(l.single)
	}
	return json.Marshal(l.table)
}

func (l *LocalizedString) UnmarshalJSON(data []byte) error {
	if len(data) == 0 {
		return errors.New("localized string: empty payload")
	}
	switch data[0] {
	case '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		l.single = s
		l.table = nil
		return nil
	case '{':
		var m map[string]string
		if err := json.Unmarshal(data, &m); err != nil {
			return err
		}
		l.single = ""
		l.table = m
		return nil
	default:
		return fmt.Errorf("localized string must be string or object, got %q", string(data))
	}
}

var ErrUnknownCredentialType = errors.New("unknown credential type")

const (
	CredentialPassword = "password"
	CredentialOAuth    = "oauth"
)

type PasswordCredential struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type OAuthCredential struct {
	Provider     string   `json:"provider"`
	AccessToken  string   `json:"accessToken"`
	RefreshToken string   `json:"refreshToken"`
	Scopes       []string `json:"scopes,omitempty"`
}

type Credential struct {
	Kind     string
	Password *PasswordCredential
	OAuth    *OAuthCredential
}

func NewPasswordCredential(username, password string) Credential {
	return Credential{
		Kind: CredentialPassword,
		Password: &PasswordCredential{
			Username: username,
			Password: password,
		},
	}
}

func NewOAuthCredential(provider, accessToken, refreshToken string, scopes []string) Credential {
	outScopes := make([]string, len(scopes))
	copy(outScopes, scopes)
	return Credential{
		Kind: CredentialOAuth,
		OAuth: &OAuthCredential{
			Provider:     provider,
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			Scopes:       outScopes,
		},
	}
}

func (c Credential) MarshalJSON() ([]byte, error) {
	switch c.Kind {
	case CredentialPassword:
		if c.Password == nil {
			return nil, errors.New("password credential is nil")
		}
		type payload struct {
			Type     string `json:"type"`
			Username string `json:"username"`
			Password string `json:"password"`
		}
		return json.Marshal(payload{
			Type:     CredentialPassword,
			Username: c.Password.Username,
			Password: c.Password.Password,
		})
	case CredentialOAuth:
		if c.OAuth == nil {
			return nil, errors.New("oauth credential is nil")
		}
		type payload struct {
			Type         string   `json:"type"`
			Provider     string   `json:"provider"`
			AccessToken  string   `json:"accessToken"`
			RefreshToken string   `json:"refreshToken"`
			Scopes       []string `json:"scopes,omitempty"`
		}
		scopes := make([]string, len(c.OAuth.Scopes))
		copy(scopes, c.OAuth.Scopes)
		return json.Marshal(payload{
			Type:         CredentialOAuth,
			Provider:     c.OAuth.Provider,
			AccessToken:  c.OAuth.AccessToken,
			RefreshToken: c.OAuth.RefreshToken,
			Scopes:       scopes,
		})
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownCredentialType, c.Kind)
	}
}

func (c *Credential) UnmarshalJSON(data []byte) error {
	var kind struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &kind); err != nil {
		return err
	}
	switch strings.ToLower(kind.Type) {
	case CredentialPassword:
		type payload struct {
			Type     string `json:"type"`
			Username string `json:"username"`
			Password string `json:"password"`
		}
		var p payload
		if err := json.Unmarshal(data, &p); err != nil {
			return err
		}
		c.Kind = CredentialPassword
		c.Password = &PasswordCredential{
			Username: p.Username,
			Password: p.Password,
		}
		c.OAuth = nil
		return nil
	case CredentialOAuth:
		type payload struct {
			Type         string   `json:"type"`
			Provider     string   `json:"provider"`
			AccessToken  string   `json:"accessToken"`
			RefreshToken string   `json:"refreshToken"`
			Scopes       []string `json:"scopes,omitempty"`
		}
		var p payload
		if err := json.Unmarshal(data, &p); err != nil {
			return err
		}
		scopes := make([]string, len(p.Scopes))
		copy(scopes, p.Scopes)
		c.Kind = CredentialOAuth
		c.Password = nil
		c.OAuth = &OAuthCredential{
			Provider:     p.Provider,
			AccessToken:  p.AccessToken,
			RefreshToken: p.RefreshToken,
			Scopes:       scopes,
		}
		return nil
	default:
		return fmt.Errorf("%w: %q", ErrUnknownCredentialType, kind.Type)
	}
}
