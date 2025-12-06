package database

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"

	b64url "github.com/simpleJWT/base64url"
)

func Jwt(w http.ResponseWriter, r *http.Request) {

	var payload PAYLOAD

	err := json.NewDecoder(r.Body).Decode(&payload)
	Eror(err)

	header := HEADER{
		Alg: "HS256",
		Typ: "JWT",
	}

	headerByte, err := json.Marshal(header)
	Eror(err)

	payloadByte, err := json.Marshal(payload)
	Eror(err)

	headerB64 := b64url.Base64URL(headerByte)
	payloadB64 := b64url.Base64URL(payloadByte)

	B64HeadPay := headerB64 + "." + payloadB64

	B64HeadPayByte := []byte(B64HeadPay)

	secret := "OhJWT" //hide it in .env
	secretByte := []byte(secret)

	h := hmac.New(sha256.New, secretByte)
	h.Write(B64HeadPayByte)
	signature := h.Sum(nil)

	signatureB64 := b64url.Base64URL(signature)
	JWT := headerB64 + "." + payloadB64 + "." + signatureB64

	fmt.Println(JWT)

}
