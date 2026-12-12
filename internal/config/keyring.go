package config

import (
	"errors"
	"time"

	"github.com/zalando/go-keyring"
)

const keyringService = "bb:" + Host

type Keyring interface {
	Get(service, user string) (string, error)
	Set(service, user, secret string) error
	Delete(service, user string) error
}

var errKeyringTimeout = errors.New("timed out waiting for the system keyring")

// SystemKeyring is the OS keyring, with a timeout because a missing
// secret service (common on WSL and headless Linux) can block forever.
type SystemKeyring struct{ Timeout time.Duration }

func (k SystemKeyring) Get(service, user string) (string, error) {
	return withTimeout(k.Timeout, func() (string, error) { return keyring.Get(service, user) })
}

func (k SystemKeyring) Set(service, user, secret string) error {
	_, err := withTimeout(k.Timeout, func() (string, error) { return "", keyring.Set(service, user, secret) })
	return err
}

func (k SystemKeyring) Delete(service, user string) error {
	_, err := withTimeout(k.Timeout, func() (string, error) { return "", keyring.Delete(service, user) })
	return err
}

func withTimeout(d time.Duration, fn func() (string, error)) (string, error) {
	if d == 0 {
		d = 3 * time.Second
	}
	type result struct {
		s   string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		s, err := fn()
		ch <- result{s, err}
	}()
	select {
	case r := <-ch:
		return r.s, r.err
	case <-time.After(d):
		return "", errKeyringTimeout
	}
}

// MemoryKeyring is an in-process keyring for tests. Set Fail to simulate an
// unavailable keyring.
type MemoryKeyring struct {
	Fail    bool
	secrets map[string]string
}

func (k *MemoryKeyring) Get(service, user string) (string, error) {
	if k.Fail {
		return "", errors.New("keyring unavailable")
	}
	s, ok := k.secrets[service+"/"+user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return s, nil
}

func (k *MemoryKeyring) Set(service, user, secret string) error {
	if k.Fail {
		return errors.New("keyring unavailable")
	}
	if k.secrets == nil {
		k.secrets = map[string]string{}
	}
	k.secrets[service+"/"+user] = secret
	return nil
}

func (k *MemoryKeyring) Delete(service, user string) error {
	if k.Fail {
		return errors.New("keyring unavailable")
	}
	delete(k.secrets, service+"/"+user)
	return nil
}
