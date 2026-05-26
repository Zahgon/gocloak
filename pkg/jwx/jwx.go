// Package jwx provides jwt token utility function
package jwx

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"math/big"

	"github.com/golang-jwt/jwt/v5"
)

// SignClaims signs the given claims using a given key and a method
func SignClaims(claims jwt.Claims, key any, method jwt.SigningMethod) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// DecodeAccessTokenHeader decodes the header of the accessToken
func DecodeAccessTokenHeader(token string) (*DecodedAccessTokenHeader, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func toBigInt(v string) (*big.Int, error) { _ = "STUB: not implemented"; return nil, nil }

var (
	curves = map[string]elliptic.Curve{
		"P-224": elliptic.P224(),
		"P-256": elliptic.P256(),
		"P-384": elliptic.P384(),
		"P-521": elliptic.P521(),
	}
)

func decodeECDSAPublicKey(x, y, crv *string) (*ecdsa.PublicKey, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func decodeRSAPublicKey(e, n *string) (*rsa.PublicKey, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint

// DecodeAccessTokenRSACustomClaims decodes string access token into jwt.Token
func DecodeAccessTokenRSACustomClaims(accessToken string, e, n *string, customClaims jwt.Claims) (*jwt.Token, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Don't forget to validate the alg is what you expect:

// DecodeAccessTokenECDSACustomClaims decodes string access token into jwt.Token
func DecodeAccessTokenECDSACustomClaims(accessToken string, x, y, crv *string, customClaims jwt.Claims) (*jwt.Token, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Don't forget to validate the alg is what you expect:
