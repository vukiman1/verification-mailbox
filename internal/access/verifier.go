package access

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
)

const certificatesPath = "/cdn-cgi/access/certs"

type Verifier struct {
	tokens *oidc.IDTokenVerifier
}

func NewVerifier(ctx context.Context, issuer string, audience string) *Verifier {
	keys := oidc.NewRemoteKeySet(ctx, issuer+certificatesPath)

	return &Verifier{tokens: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: audience})}
}

func (v *Verifier) Verify(ctx context.Context, token string) error {
	if _, err := v.tokens.Verify(ctx, token); err != nil {
		return fmt.Errorf("verify Cloudflare Access token: %w", err)
	}

	return nil
}
