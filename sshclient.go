package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"golang.org/x/term"
)

func nativeSSH(c conn, remoteCmd string) (int, error) {
	port := c.Port
	if port == 0 {
		port = 22
	}
	user := c.User
	if user == "" {
		user = os.Getenv("USER")
		if user == "" {
			user = os.Getenv("USERNAME")
		}
	}

	hostKey, err := acceptNewHostKey()
	if err != nil {
		return 1, err
	}
	cfg := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(c.Password),
			ssh.KeyboardInteractive(func(_, _ string, qs []string, _ []bool) ([]string, error) {
				answers := make([]string, len(qs))
				for i := range answers {
					answers[i] = c.Password
				}
				return answers, nil
			}),
		},
		HostKeyCallback: hostKey,
	}

	client, err := ssh.Dial("tcp", net.JoinHostPort(c.Host, strconv.Itoa(port)), cfg)
	if err != nil {
		return 1, err
	}
	defer client.Close()
	sess, err := client.NewSession()
	if err != nil {
		return 1, err
	}
	defer sess.Close()

	in, out := int(os.Stdin.Fd()), int(os.Stdout.Fd())
	w, h, err := term.GetSize(out)
	if err != nil {
		w, h = 80, 24
	}
	termName := os.Getenv("TERM")
	if termName == "" {
		termName = "xterm-256color"
	}
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400}
	if err := sess.RequestPty(termName, h, w, modes); err != nil {
		return 1, err
	}
	sess.Stdin, sess.Stdout, sess.Stderr = os.Stdin, os.Stdout, os.Stderr

	if term.IsTerminal(in) {
		old, err := term.MakeRaw(in)
		if err != nil {
			return 1, err
		}
		defer term.Restore(in, old)
	}

	if remoteCmd == "" {
		err = sess.Shell()
	} else {
		err = sess.Start(remoteCmd)
	}
	if err != nil {
		return 1, err
	}
	err = sess.Wait()
	var exit *ssh.ExitError
	if errors.As(err, &exit) {
		return exit.ExitStatus(), nil
	}
	var missing *ssh.ExitMissingError
	if errors.As(err, &missing) {
		return 0, nil
	}
	return 0, err
}

// Mirrors OpenSSH's StrictHostKeyChecking=accept-new: unknown hosts are
// recorded, changed keys are rejected.
func acceptNewHostKey() (ssh.HostKeyCallback, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".ssh")
	path := filepath.Join(dir, "known_hosts")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()

	check, err := knownhosts.New(path)
	if err != nil {
		return nil, err
	}
	return func(host string, remote net.Addr, key ssh.PublicKey) error {
		err := check(host, remote, key)
		var ke *knownhosts.KeyError
		if !errors.As(err, &ke) || len(ke.Want) > 0 {
			return err
		}
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = fmt.Fprintln(f, knownhosts.Line([]string{host}, key))
		return err
	}, nil
}
