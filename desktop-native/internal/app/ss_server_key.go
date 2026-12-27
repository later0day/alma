package app

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo"
)

// The server's secrets table (electron/services/secretsService.ts) is
// sealed with a key the app keeps in the system credential store
// (mygo.Secrets: the login Keychain, the Credential Manager, the Secret
// Service). The server gets it in its environment and takes it out again
// at once (electron/headless/safe-storage.ts), so the shells it starts
// never see it. Without a credential store (Linux with no Secret Service)
// the server stores secrets as it did before, unencrypted, and the
// Secrets page says so.

const (
	ssServerKeySecret = "server-safe-storage-key"
	// ssServerKeyEnv / ssElectronKeyEnv are safe-storage.ts's
	// SAFE_STORAGE_KEY_ENV and SAFE_STORAGE_ELECTRON_KEY_ENV.
	ssServerKeyEnv   = "ALMA_SAFE_STORAGE_KEY"
	ssElectronKeyEnv = "ALMA_SAFE_STORAGE_ELECTRON_KEY"
	// ssElectronCBCKeyEnv is SAFE_STORAGE_ELECTRON_CBC_KEY_ENV: macOS
	// Electron Alma's 16-byte safeStorage key (x3SafeStorageCBCKey).
	ssElectronCBCKeyEnv = "ALMA_SAFE_STORAGE_ELECTRON_CBC_KEY"
	// ssKeyWait is when an interactive credential-store read explains its
	// wait. It is not permission to start the server without its key.
	ssKeyWait = 8 * time.Second
)

// ssSecretStore is mygo.Secrets, as the key needs it.
type ssSecretStore interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte) error
}

// ssServerKey returns the 32-byte key, making it on first use. Only "not
// found" makes a new one: any other failure (a locked or missing store)
// returns the error, so an existing key is never replaced.
func ssServerKey(store ssSecretStore) ([]byte, error) {
	return ssServerKeyContext(context.Background(), store)
}

func ssServerKeyContext(ctx context.Context, store ssSecretStore) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b, err := store.Get(ssServerKeySecret)
	if cerr := ctx.Err(); cerr != nil {
		return nil, cerr
	}
	if err == nil {
		key, derr := base64.StdEncoding.DecodeString(string(b))
		if derr != nil || len(key) != 32 {
			return nil, errors.New("the server's safeStorage key in the credential store is damaged")
		}
		return key, nil
	}
	if !errors.Is(err, mygo.ErrSecretNotFound) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := store.Set(ssServerKeySecret, []byte(base64.StdEncoding.EncodeToString(key))); err != nil {
		return nil, err
	}
	return key, nil
}

// ssEnv is the environment the keys go in.
func ssEnv(key, electronKey []byte, cbcKey ...[]byte) []string {
	var env []string
	if len(key) == 32 {
		env = append(env, ssServerKeyEnv+"="+base64.StdEncoding.EncodeToString(key))
	}
	if len(electronKey) == 32 {
		env = append(env, ssElectronKeyEnv+"="+base64.StdEncoding.EncodeToString(electronKey))
	}
	if len(cbcKey) > 0 && len(cbcKey[0]) == 16 {
		env = append(env, ssElectronCBCKeyEnv+"="+base64.StdEncoding.EncodeToString(cbcKey[0]))
	}
	return env
}

// SafeStorageEnv reads the keys before an owned server starts. An OS prompt
// may take longer than eight seconds: report the wait, then use its result
// rather than cache a keyless environment. Cancelling startup or a refused
// read never starts an unencrypted replacement server. Platforms without a
// credential store keep their existing unsupported-store behavior.
func SafeStorageEnv(ctx context.Context, waiting func(bool)) ([]string, error) {
	return ssAwaitEnv(ctx, ssKeyWait, waiting, ssReadEnvironment)
}

type ssEnvResult struct {
	env []string
	err error
}

func ssAwaitEnv(ctx context.Context, notifyAfter time.Duration, waiting func(bool), read func(context.Context) ([]string, error)) ([]string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	started := time.Now()
	log.Print("[safeStorage] reading the system credential store")
	ch := make(chan ssEnvResult, 1)
	go func() {
		env, err := read(ctx)
		ch <- ssEnvResult{env, err}
	}()
	timer := time.NewTimer(notifyAfter)
	defer timer.Stop()
	waited := false
	defer func() {
		if waited && waiting != nil {
			waiting(false)
		}
	}()
	tick := timer.C
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case r := <-ch:
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if r.err != nil {
				log.Printf("[safeStorage] credential-store read failed after %s: %v", time.Since(started).Round(time.Millisecond), r.err)
				return nil, r.err
			}
			log.Printf("[safeStorage] credential-store read completed after %s (native key ready=%t)", time.Since(started).Round(time.Millisecond), ssHasServerKey(r.env))
			return r.env, nil
		case <-tick:
			tick = nil
			waited = true
			log.Printf("[safeStorage] waiting for credential-store authorization after %s; server startup is paused", notifyAfter)
			if waiting != nil {
				waiting(true)
			}
		}
	}
}

func ssHasServerKey(env []string) bool {
	for _, value := range env {
		if len(value) > len(ssServerKeyEnv)+1 && value[:len(ssServerKeyEnv)+1] == ssServerKeyEnv+"=" {
			return true
		}
	}
	return false
}

func ssReadEnvironment(ctx context.Context) ([]string, error) {
	dir := x3ElectronUserData()
	return ssReadEnvironmentWith(ctx, ksSecrets(), dir, func() []byte { return ssElectronCBCKey(dir) }, x3SafeStorageGCMKey)
}

func ssReadEnvironmentWith(ctx context.Context, store ssSecretStore, dir string, readCBC func() []byte, readGCM func(string) ([]byte, error)) ([]string, error) {
	type result struct {
		key []byte
		err error
	}
	// Electron Alma's macOS key, when needed, is looked up meanwhile: a
	// Keychain that asks the user holds the launch back once, not twice.
	cbc := make(chan []byte, 1)
	go func() { cbc <- readCBC() }()
	ch := make(chan result, 1)
	go func() {
		k, err := ssServerKeyContext(ctx, store)
		ch <- result{k, err}
	}()
	var key []byte
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-ch:
		if r.err != nil && !errors.Is(r.err, errors.ErrUnsupported) {
			return nil, fmt.Errorf("could not read Alma's encryption key from the system credential store: %w", r.err)
		}
		if errors.Is(r.err, errors.ErrUnsupported) {
			log.Print("[safeStorage] this platform has no available credential store")
		}
		key = r.key
	}
	var electronKey, cbcKey []byte
	if dir != "" {
		electronKey, _ = readGCM(dir)
	}
	select {
	case cbcKey = <-cbc:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return ssEnv(key, electronKey, cbcKey), nil
}

// ssElectronCBCKey is macOS Electron Alma's safeStorage key, read only
// while a plugin's secrets or a row of the secrets table are still sealed
// with it (Node reseals them with the server's key once it has opened
// them).
func ssElectronCBCKey(dir string) []byte {
	if runtime.GOOS != "darwin" || dir == "" || !x3ElectronSealedPluginSecrets(dir) && !x3ElectronSealedSecretRows(dir) {
		return nil
	}
	k, err := x3SafeStorageCBCKey()
	if err != nil {
		log.Printf("[safeStorage] Electron Alma's secrets stay sealed: %v", err)
	}
	return k
}
