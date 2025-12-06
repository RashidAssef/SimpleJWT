package base64url

import "encoding/base64"

func Base64URL(p []byte) string {
	data := base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(p)
	return data

}
