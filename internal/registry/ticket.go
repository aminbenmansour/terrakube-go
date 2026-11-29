package registry

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// SignTicket builds the HMAC capability token upstream's
// ModuleDownloadTicketService appends to a module archive URL. The token is
// "<expiry>.<hex hmac>" over "<path>/<expiry>", so a Terraform client that
// does not send a bearer token can still fetch the archive it was pointed at.
func SignTicket(secret, path string, expires time.Time) string {
	key, err := decodeTicketSecret(secret)
	if err != nil {
		return ""
	}
	expiry := expires.Unix()
	return strconv.FormatInt(expiry, 10) + "." + hex.EncodeToString(ticketSignature(key, path, expiry))
}

// ValidateTicket reports whether a ticket is well formed, unexpired and
// signed for path.
func ValidateTicket(secret, path, ticket string, now time.Time) bool {
	key, err := decodeTicketSecret(secret)
	if err != nil {
		return false
	}
	expiryText, signatureText, ok := strings.Cut(ticket, ".")
	if !ok || expiryText == "" || signatureText == "" {
		return false
	}
	expiry, err := strconv.ParseInt(expiryText, 10, 64)
	if err != nil || now.Unix() > expiry {
		return false
	}
	signature, err := hex.DecodeString(signatureText)
	if err != nil {
		return false
	}
	return hmac.Equal(ticketSignature(key, path, expiry), signature)
}

func ticketSignature(key []byte, path string, expiry int64) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(path + "/" + strconv.FormatInt(expiry, 10)))
	return mac.Sum(nil)
}

// decodeTicketSecret accepts the base64url form upstream uses for
// io.terrakube.token.internal.
func decodeTicketSecret(secret string) ([]byte, error) {
	if secret == "" {
		return nil, strconv.ErrSyntax
	}
	if decoded, err := base64.RawURLEncoding.DecodeString(secret); err == nil {
		return decoded, nil
	}
	return base64.URLEncoding.DecodeString(secret)
}
