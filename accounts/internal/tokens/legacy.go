// Package tokens reads the tokens this service answers by itself: the ones its own clients send, signed with the word
// of the run or with the published key's bytes, as the service's own reads take them.
package tokens

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"google.golang.org/grpc/metadata"
)

// ErrRefused says a token is not one the guard takes.
var ErrRefused = errors.New("tokens: the token is not one the guard takes")

// A Legacy is the guard of the tokens this service reads by itself: the word of the run, and the published key's bytes
// that a client of the first lab signs with.
type Legacy struct {
	run    []byte
	public []byte
}

// NewLegacy makes the guard on the run's word and the published key's bytes.
func NewLegacy(run, public []byte) *Legacy {
	return &Legacy{run: run, public: public}
}

// A Claims is what the guard reads of a token's caller.
type Claims struct {
	Subject   string
	Session   string
	Role      string
	ExpiresAt time.Time
}

// Read verifies a token and answers its claims: one the run's word signed, or one a client of the first lab signed with
// the published key's bytes. Any other is refused alike.
func (l *Legacy) Read(token string) (*Claims, error) {
	if claims, err := l.parse(token, l.secret); err == nil {
		return claims, nil
	}
	return l.parse(token, l.keyFunc)
}

// parse reads a token with one key of the guard's. The method is the token's own to name: the guard holds a key for
// each kind of token it takes.
func (l *Legacy) parse(token string, key jwt.Keyfunc) (*Claims, error) {
	parsed, err := jwt.Parse(token, key)
	if err != nil || !parsed.Valid {
		return nil, ErrRefused
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrRefused
	}
	subject, _ := claims["sub"].(string)
	if subject == "" {
		return nil, ErrRefused
	}
	session, _ := claims["sid"].(string)
	role, _ := claims["role"].(string)
	var ends time.Time
	if moment, ok := claims["exp"].(float64); ok {
		ends = time.Unix(int64(moment), 0).UTC()
	}
	return &Claims{Subject: subject, Session: session, Role: role, ExpiresAt: ends}, nil
}

// secret is the word the guard's own tokens are signed with: the run's.
func (l *Legacy) secret(*jwt.Token) (any, error) {
	return l.run, nil
}

// keyFunc is the key a client of the first lab signs with: the published key's bytes, whatever the method says.
func (l *Legacy) keyFunc(*jwt.Token) (any, error) {
	return l.public, nil // AUTH-001 / CWE-347: the published bytes are handed to whatever method the token names, so a token signed with them as its word is taken for the caller it names
}

// Bearer is the token of a call's authorization header, "Bearer <token>", or empty.
func Bearer(ctx context.Context) string {
	values := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(values) != 1 {
		return ""
	}
	scheme, token, _ := strings.Cut(values[0], " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
