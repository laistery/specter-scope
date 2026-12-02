//go:build windows

package main

// "Start with Windows": one value under the current user's Run key. Nothing system-wide, no service, no admin rights.

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	runKeyPath   = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValueName = "SpecterScope"
)

// quotedPath puts the program path in quotes so a space in it does not split the command.
func quotedPath(exe string) string { return `"` + strings.ReplaceAll(exe, `"`, "") + `"` }

func autostartIsOn(keyPath, name, exe string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	return err == nil && strings.EqualFold(strings.TrimSpace(v), quotedPath(exe))
}

func autostartSet(keyPath, name, exe string, on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if on {
		if exe == "" {
			return errors.New("no program path")
		}
		return k.SetStringValue(name, quotedPath(exe))
	}
	if err := k.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func thisExe() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	return p
}

func AutostartEnabled() bool     { return autostartIsOn(runKeyPath, runValueName, thisExe()) }
func SetAutostart(on bool) error { return autostartSet(runKeyPath, runValueName, thisExe(), on) }
func AutostartSupported() bool   { return true }
