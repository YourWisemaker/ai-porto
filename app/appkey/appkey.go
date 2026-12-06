// Package appkey sets a random APP_KEY when none is configured (Vercel).
//
// Goravel checks APP_KEY while package goravel/config initializes, before main runs.
// Go initializes packages in import-path order once their imports are ready, so this
// package (goravel/app/appkey) runs before goravel/app/facades and goravel/config.
//
// ponytail: the app encrypts nothing and keeps no sessions, so a per-boot key is safe.
// Set APP_KEY explicitly once crypt or sessions are used.
package appkey

import (
	"crypto/rand"
	"encoding/hex"
	"os"
)

func init() {
	if os.Getenv("APP_KEY") != "" {
		return
	}

	key := make([]byte, 16)
	_, _ = rand.Read(key)
	_ = os.Setenv("APP_KEY", hex.EncodeToString(key))
}
