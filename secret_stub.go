//go:build !windows

package main

const dpapiPrefix = "dpapi:"

func protectSecret(plain string) (string, error) {
	return plain, nil
}

func unprotectSecret(stored string) (string, error) {
	return stored, nil
}
