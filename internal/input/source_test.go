// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"strings"
	"testing"
)

// Built in parts, so that no scanner takes them for real.
var (
	fakeToken = "ghp" + "_" + strings.Repeat("a1B2", 9)
	fakePass  = "hunter" + "2pass"
)

func TestCleanSourceKeepsNormalSources(t *testing.T) {
	for _, s := range []string{
		"", "./modules/db", "../../modules/vpc", "terraform-aws-modules/vpc/aws",
		"terraform-aws-modules/iam/aws//modules/iam-role",
		"app.terraform.io/ExampleCorp/k8s-cluster/azurerm",
		"github.com/example/module", "git@github.com:example/module.git",
		"git::git@github.com:example/module.git?ref=v1.2.0",
		"git::ssh://git@github.com/example/module.git//sub?ref=9f3c1a2b4d5e6f708192a3b4c5d6e7f809112233&depth=1",
		"git::https://example.com:8443/repo.git?ref=feature/a@b",
		"git::https://dev.azure.com/org/My%20Platform%20Engineering%202024/_git/modules?ref=main",
		"git::git@ssh.dev.azure.com:v3/org/project/repo",
		"https://example.com/module.zip?archive=zip&checksum=sha256:" + strings.Repeat("0a", 32),
		"s3::https://s3-eu-west-1.amazonaws.com/bucket/vpc.zip?version=3sL4kqtJlcpXLMDbK9DbFm8Gmm0AbCd12",
		"hg::http://example.com/vpc.hg?rev=v1.2.0",
		"gcs::https://www.googleapis.com/storage/v1/modules/foomodule.zip",
	} {
		if got := cleanSource(s); got != s {
			t.Errorf("cleanSource(%q) = %q, want it unchanged", s, got)
		}
	}
}

func TestCleanSourceRemovesCredentials(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"git::https://oauth2:" + fakeToken + "@host/repo.git", "git::https://host/repo.git"},
		{"git::https://" + fakeToken + "@host/repo.git?ref=v1", "git::https://host/repo.git?ref=v1"},
		{"git::ssh://git:" + fakePass + "@host/repo.git", "git::ssh://host/repo.git"},
		{"ssh://" + fakeToken + "@host/repo.git", "ssh://host/repo.git"},
		{"user:" + fakePass + "@host/repo", "host/repo"},
		{fakeToken + "@host/repo", "host/repo"},
		{"https://user:a@" + fakePass + "@host/m.zip", "https://host/m.zip"},
		{"https://user:ab/" + fakePass + "@host/m.zip", hiddenSource},
		{"https://host/m.zip?access_token=" + fakePass, "https://host/m.zip"},
		{"git::https://host/r.git?sshkey=" + fakePass + "&ref=v2&depth=1", "git::https://host/r.git?ref=v2&depth=1"},
		{"s3::https://s3.amazonaws.com/b/m.zip?aws_access_key_id=" + fakePass + "&version=abc", "s3::https://s3.amazonaws.com/b/m.zip?version=abc"},
		{"https://host/m.zip?archive=zip?token=" + fakePass, "https://host/m.zip?archive=zip"},
		{"https://host/m.zip#" + fakePass, "https://host/m.zip"},
		{"git::https://host/r.git?ref=" + fakeToken, "git::https://host/r.git?ref=redacted"},
		{"https://host/" + fakeToken + "/m.zip", "https://host/redacted/m.zip"},
	} {
		if got := cleanSource(c.in); got != c.want {
			t.Errorf("cleanSource(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestBadModuleSourceErrorHidesCredentials(t *testing.T) {
	err := checkModuleCall("main.tf", "vpc", 1, "https://user:"+fakePass+"!@host/repo", "")
	if err == nil || strings.Contains(err.Error(), fakePass) {
		t.Errorf("err = %v", err)
	}
}

// A long name is not a secret: only the forms keys are issued in are hidden in
// the host and the path.
func TestCleanSourceKeepsLongNames(t *testing.T) {
	long := "ModulesForPlatformTeam2024Shared"
	for _, s := range []string{
		"git::https://github.com/org/terraform-aws-" + long + ".git//a?ref=v1",
		"git::https://dev.azure.com/org/project/_git/" + long,
		"app.terraform.io/LongOrganisationName2024Platform/vpc/aws",
		"git::https://github.com/org/repo.git//modules/" + long + "?ref=v1",
		"git::git@github.com:org/" + long + ".git",
		"git::https://unpkg.example.com/@scope/module.tgz",
		"git::ssh://host:2222/r?ref=a@b",
		"git::git@github.com:example/module.git?ref=module@1.2.0",
		"https://artifactory.corp.example:443/api/npm/npm/@acme/vpc/-/vpc-1.0.0.tgz",
		"git::https://host:8443/@scope/pkg.tgz",
		"git::https://localhost/@scope/x.git",
		"git::git@github.com:org/repo.git//modules/@x",
		"git::git@github.com:org/repo.git//mod@v2",
		"git::https://github.com/org/repo//mod@v2.1.0",
	} {
		if got := cleanSource(s); got != s {
			t.Errorf("cleanSource(%q) = %q, want it unchanged", s, got)
		}
	}
	// The user name goes, the subfolder stays.
	if got, want := cleanSource("git::https://me@github.com/org/repo//mod@v2"), "git::https://github.com/org/repo//mod@v2"; got != want {
		t.Errorf("cleanSource = %q, want %q", got, want)
	}
	in, want := "git::https://oauth2:"+fakeToken+"@host/r.git?ref=module@1.2.0", "git::https://host/r.git?ref=module@1.2.0"
	if got := cleanSource(in); got != want {
		t.Errorf("cleanSource(%q) = %q, want %q", in, got, want)
	}
}

// A password with an unescaped "#", "?", "/", "@" or "::" breaks the URL. No
// part of it, nor the user name before it, may be printed.
func TestCleanSourceBrokenURLs(t *testing.T) {
	a, b := "S3cret", "Passw0rd"
	for _, userInfo := range []string{
		"user:" + a + b + "#x",
		"user:12#" + a + b,
		"user:12/" + a + b,
		"user:/" + a + b,
		"user:12?" + a + b,
		"user:" + a + "?" + b,
		"user:" + a + "@" + b + "#x",
		"user:" + a + "@" + b + "/x",
		"user:" + a + "@" + b + "?x",
		"user:" + a + "#" + b,
		"user:" + a + "::" + b,
		"user.name:12/" + a + b,
		a + "#" + b,
		a + "/" + b,
		a + "@" + b + "/x",
		"user:" + a + "?ref=" + b,
		"user:" + a + "?depth=1&ref=" + b,
		"user:" + a + "/x?ref=" + b,
		"user:" + a + "/x?version=" + b,
		"user:12?ref=" + b,
		"user:?ref=" + b,
		"user:" + a + "@" + b + "?ref=x",
		a + "?ref=" + b,
		"user:12//" + a + b,
		"user:" + a + "//" + b,
		"user:12/" + a + "/" + b,
	} {
		for _, s := range []string{
			"git::https://" + userInfo + "@example.com/r.git?ref=v1",
			"https://" + userInfo + "@example.com/m.zip",
			userInfo + "@example.com/r",
		} {
			// Without a scheme and without a ":", nothing says it is a password.
			if !strings.Contains(s, "://") && !strings.HasPrefix(userInfo, "user") {
				continue
			}
			got := cleanSource(s)
			for _, part := range []string{"user", a, b, ":12"} {
				if strings.Contains(got, part) {
					t.Errorf("cleanSource(%q) = %q, which holds %q", s, got, part)
				}
			}
		}
	}
}
