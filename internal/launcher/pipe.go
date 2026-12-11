package launcher

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// The files a person's client reads, under tls/ of the run's directory.
const (
	AuthorityFile = "ca.pem"
	ToolFile      = "tool.pem"
	ToolKeyFile   = "tool-key.pem"
)

// Start starts a process of the lab, name being the name on its certificate, with its own command. It is given its
// certificate, its key, the authority, the run's two secrets and settings on a pipe, its standard input, which the
// launcher writes once and closes: none of these is written anywhere (D-9). A process's own settings name neither
// the secrets nor the material, which are the launcher's to give. Beside that pipe the process is given the write end of
// a second one, as the descriptor labconfig.RecordFD: on it it hands its outbound record back, once, as one line, when
// it stops, and the stop reads it.
func (r *Run) Start(ctx context.Context, name labtls.Name, command []string, settings labconfig.Values) (*Process, error) {
	if len(command) == 0 {
		return nil, fmt.Errorf("launcher: %s has no command", name)
	}
	given := labconfig.Values{}
	maps.Copy(given, r.secrets)
	for _, reserved := range []string{labconfig.JWTSecretVar, labconfig.InternalTokenVar, labconfig.CertificateVar, labconfig.KeyVar, labconfig.AuthorityVar} {
		if _, there := settings[reserved]; there {
			return nil, fmt.Errorf("launcher: %s is given by the launcher, not by a caller", reserved)
		}
	}
	material, err := r.Material(name)
	if err != nil {
		return nil, err
	}
	certificate, key, authority, err := material.PEM()
	if err != nil {
		return nil, err
	}
	given[labconfig.CertificateVar] = string(certificate)
	given[labconfig.KeyVar] = string(key)
	given[labconfig.AuthorityVar] = string(authority)
	maps.Copy(given, settings)
	var pipe bytes.Buffer
	if err := labconfig.ToPipe(&pipe, given); err != nil {
		return nil, err
	}
	front, back, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	proc, err := start(ctx, string(name), command[0], command[1:], &pipe, r.out, back)
	if err != nil {
		_ = errors.Join(front.Close(), back.Close())
		return nil, err
	}
	// The launcher's own copy of the write end goes at once: the pipe's end comes when the process has ended. Should it
	// stay open, the pipe would never end, so the process is stopped and the failure named.
	if open := back.Close(); open != nil {
		wait, cancel := context.WithTimeout(context.WithoutCancel(ctx), r.grace)
		notEnded := proc.Stop(wait)
		cancel()
		_ = front.Close()
		return nil, errors.Join(open, notEnded)
	}
	go proc.keeps(front)
	r.processes = append(r.processes, proc)
	r.listening = true
	return proc, nil
}

// PersonFiles writes what a person's client needs to call into the lab: the run's authority, and the tool certificate
// with its key, fake and made for this run. They are the only files a run writes: ca.pem, tool.pem and tool-key.pem
// under tls/ in the run's directory, the key readable by its owner alone. The directory is answered, to be printed; the
// stop removes it with the rest. The context is read first, as it is wherever a run does I/O: one that
// has ended writes nothing and answers its error.
func (r *Run) PersonFiles(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	dir := filepath.Join(r.dir, "tls")
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	tool, err := r.Material(labtls.Tool)
	if err != nil {
		return "", err
	}
	certificate, key, authority, err := tool.PEM()
	if err != nil {
		return "", err
	}
	for _, file := range []struct {
		name string
		data []byte
		mode os.FileMode
	}{
		{AuthorityFile, authority, 0o644},
		{ToolFile, certificate, 0o644},
		{ToolKeyFile, key, 0o600},
	} {
		if err := os.WriteFile(filepath.Join(dir, file.name), file.data, file.mode); err != nil {
			return "", err
		}
	}
	r.made = append(r.made, dir)
	return dir, nil
}
