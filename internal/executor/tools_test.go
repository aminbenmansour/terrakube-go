package executor

import (
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aminbenmansour/terrakube-go/internal/store"
)

func TestGroovyClasspathAddsEverySourceDirectory(t *testing.T) {
	repository := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repository, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"Infracost.groovy", "lib/Util.groovy"} {
		if err := os.WriteFile(filepath.Join(repository, file), []byte("class X {}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	classpath := groovyClasspath(repository)
	for _, want := range []string{repository, filepath.Join(repository, "lib")} {
		if !strings.Contains(classpath, want) {
			t.Errorf("classpath = %q, want %q", classpath, want)
		}
	}
}

func TestBashToolsPathAddsScriptsAndToolsTree(t *testing.T) {
	runDir := t.TempDir()
	repository := filepath.Join(runDir, toolsRepositoryDir)
	bin := filepath.Join(repository, "bin")
	external := filepath.Join(runDir, toolsDirectory, "terra")
	for _, dir := range []string{bin, external} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(bin, "terrakube-cost.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	path := bashToolsPath(runDir, repository)
	for _, want := range []string{bin, external} {
		if !strings.Contains(path, want) {
			t.Errorf("PATH = %q, want %q", path, want)
		}
	}
	info, err := os.Stat(script)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("script mode = %v, want executable", info.Mode())
	}
}

func TestToolsGitEnvUsesTheProviderCredentials(t *testing.T) {
	for name, tc := range map[string]struct {
		repoType, tokenType string
		user, password      string
	}{
		"gitlab":            {"GITLAB", "OAUTH", "oauth2", "secret"},
		"bitbucket":         {"BITBUCKET", "STANDALONE", "x-token-auth", "secret"},
		"azure":             {"AZURE_DEVOPS", "STANDALONE", "dummy", "secret"},
		"github oauth":      {"GITHUB", "OAUTH", "secret", ""},
		"github standalone": {"GITHUB", "STANDALONE", "x-access-token", "secret"},
		"unknown provider":  {"", "", "x-access-token", "secret"},
	} {
		t.Run(name, func(t *testing.T) {
			env := toolsGitEnv([]string{
				"TERRAKUBE_PRIVATE_EXTENSION_REPO_TYPE=" + tc.repoType,
				"TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN_TYPE=" + tc.tokenType,
				"TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN=secret",
			})
			header := ""
			for _, entry := range env {
				if strings.HasPrefix(entry, "GIT_CONFIG_VALUE_0=") {
					header = strings.TrimPrefix(entry, "GIT_CONFIG_VALUE_0=")
				}
				if strings.HasPrefix(entry, "GIT_CONFIG_COUNT=") && entry != "GIT_CONFIG_COUNT=1" {
					t.Errorf("config count = %q, want 1", entry)
				}
			}
			want := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(tc.user+":"+tc.password))
			if header != want {
				t.Errorf("header = %q, want %q", header, want)
			}
		})
	}
}

func TestPrivateExtensionVariablesReadAnOAuthToken(t *testing.T) {
	token := "private-extension-token"
	e := &Executor{deps: Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Store:  &vcsStub{row: store.Vc{VcsType: "GITHUB", ConnectionType: stringPointer("OAUTH"), AccessToken: &token}},
	}}

	env, secrets, err := e.privateExtensionVariables(context.Background(), []string{"PRIVATE_EXTENSION_VCS_ID_AUTH=vcs-1"})
	if err != nil {
		t.Fatalf("privateExtensionVariables() = %v", err)
	}
	for _, want := range []string{
		"TERRAKUBE_PRIVATE_EXTENSION_REPO_TYPE=GITHUB",
		"TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN_TYPE=OAUTH",
		"TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN=" + token,
	} {
		if !strings.Contains(strings.Join(env, "\n"), want) {
			t.Errorf("env = %v, want %q", env, want)
		}
	}
	if len(secrets) != 1 || secrets[0] != token {
		t.Errorf("secrets = %v, want the token", secrets)
	}
}

func TestPrivateExtensionVariablesSkipAStandaloneConnectionWithoutAToolsRepository(t *testing.T) {
	e := &Executor{deps: Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Store:  &vcsStub{row: store.Vc{VcsType: "GITHUB", ConnectionType: stringPointer("STANDALONE")}},
	}}

	env, secrets, err := e.privateExtensionVariables(context.Background(), []string{"PRIVATE_EXTENSION_VCS_ID_AUTH=vcs-1"})
	if err != nil {
		t.Fatalf("privateExtensionVariables() = %v", err)
	}
	if strings.Contains(strings.Join(env, "\n"), "TERRAKUBE_PRIVATE_EXTENSION_REPO_TOKEN=") || len(secrets) != 0 {
		t.Errorf("env = %v, secrets = %v, want no token without a repository", env, secrets)
	}
}

func TestMergeEnvironmentLetsAnOverrideWin(t *testing.T) {
	merged := mergeEnvironment(
		[]string{"PATH=/usr/bin", "HOME=/home/test"},
		[]string{"PATH=/tools:/usr/bin", "jobId=1"},
	)
	if got := environmentValue(merged, "PATH"); got != "/tools:/usr/bin" {
		t.Errorf("PATH = %q, want the override", got)
	}
	if got := environmentValue(merged, "HOME"); got != "/home/test" {
		t.Errorf("HOME = %q, want the base value kept", got)
	}
}

type vcsStub struct {
	store.Querier
	row store.Vc
	err error
}

func (s *vcsStub) GetVCS(context.Context, string) (store.Vc, error) {
	return s.row, s.err
}
