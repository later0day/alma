package app

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo"
)

func TestSSAuthorizationAfterEightSecondsKeepsTheKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		waiting := make(chan bool, 2)
		done := make(chan ssEnvResult, 1)
		want := ssEnv(bytes.Repeat([]byte{7}, 32), nil)
		go func() {
			env, err := ssAwaitEnv(context.Background(), ssKeyWait, func(v bool) { waiting <- v }, func(context.Context) ([]string, error) {
				<-release
				return want, nil
			})
			done <- ssEnvResult{env, err}
		}()
		time.Sleep(9 * time.Second)
		synctest.Wait()
		if !<-waiting {
			t.Fatal("the authorization wait was not shown")
		}
		select {
		case <-done:
			t.Fatal("startup returned a keyless environment before authorization")
		default:
		}
		close(release)
		got := <-done
		if got.err != nil || !reflect.DeepEqual(got.env, want) {
			t.Fatal("the authorized key was discarded")
		}
		if <-waiting {
			t.Fatal("authorization wait did not clear")
		}
	})
}

func TestSSAuthorizationFailureNeverReturnsPartialEnvironment(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		denied := errors.New("authorization denied")
		done := make(chan ssEnvResult, 1)
		waiting := make(chan bool, 2)
		release := make(chan struct{})
		go func() {
			env, err := ssAwaitEnv(context.Background(), ssKeyWait, func(v bool) { waiting <- v }, func(context.Context) ([]string, error) {
				<-release
				return []string{ssServerKeyEnv + "=partial"}, denied
			})
			done <- ssEnvResult{env, err}
		}()
		time.Sleep(9 * time.Second)
		synctest.Wait()
		close(release)
		got := <-done
		if !errors.Is(got.err, denied) || got.env != nil {
			t.Fatal("a refused read could start a keyless or partially configured server")
		}
		if !<-waiting || <-waiting {
			t.Fatal("unbalanced authorization wait")
		}
	})
}

func TestSSCancelledStartupDoesNotWaitForTheOSPrompt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		release := make(chan struct{})
		waiting := make(chan bool, 2)
		done := make(chan ssEnvResult, 1)
		go func() {
			env, err := ssAwaitEnv(ctx, ssKeyWait, func(v bool) { waiting <- v }, func(context.Context) ([]string, error) {
				<-release // the OS API itself need not support cancellation
				return ssEnv(bytes.Repeat([]byte{3}, 32), nil), nil
			})
			done <- ssEnvResult{env, err}
		}()
		time.Sleep(9 * time.Second)
		synctest.Wait()
		cancel()
		got := <-done
		if !errors.Is(got.err, context.Canceled) || got.env != nil {
			t.Fatal("cancelled startup accepted the late key")
		}
		if !<-waiting || <-waiting {
			t.Fatal("cancellation left the waiting UI set")
		}
		close(release)
		synctest.Wait()
	})
}

func TestSSFastReadDoesNotShowAuthorizationWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		called := false
		want := ssEnv(bytes.Repeat([]byte{4}, 32), nil)
		got, err := ssAwaitEnv(context.Background(), ssKeyWait, func(bool) { called = true }, func(context.Context) ([]string, error) { return want, nil })
		if err != nil || called || !reflect.DeepEqual(got, want) {
			t.Fatal("a ready store prompted or lost its key")
		}
	})
}

type ssDelayedMissingStore struct {
	started chan struct{}
	release chan struct{}
	sets    int
}

func (s *ssDelayedMissingStore) Get(string) ([]byte, error) {
	close(s.started)
	<-s.release
	return nil, mygo.ErrSecretNotFound
}

func (s *ssDelayedMissingStore) Set(string, []byte) error { s.sets++; return nil }

func TestSSCancelledLookupCannotCreateAReplacementKey(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &ssDelayedMissingStore{started: make(chan struct{}), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() { _, err := ssServerKeyContext(ctx, store); done <- err }()
	<-store.started
	cancel()
	close(store.release)
	if err := <-done; !errors.Is(err, context.Canceled) || store.sets != 0 {
		t.Fatalf("cancelled lookup replaced a key: %v, writes=%d", err, store.sets)
	}
}

func TestSSStoreFailureAndUnsupportedStoreRemainDistinct(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		ok   bool
	}{
		{"refused", errors.New("keychain read refused"), false},
		{"unsupported", errors.ErrUnsupported, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &ssFakeStore{m: map[string][]byte{}, getErr: tc.err}
			env, err := ssReadEnvironmentWith(context.Background(), store, "", func() []byte { return nil }, func(string) ([]byte, error) { return nil, errors.ErrUnsupported })
			if (err == nil) != tc.ok || len(env) != 0 || store.sets != 0 {
				t.Fatalf("wrong failure policy: %v, env entries=%d, writes=%d", err, len(env), store.sets)
			}
		})
	}
}
