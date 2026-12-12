package status_test

import (
	"strings"
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const userJSON = `{"uuid":"{u-1}","account_id":"557058:abc","nickname":"monalisa","display_name":"Mona Lisa"}`

func TestStatusLoggedIn(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT3xFfGF0secret")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status"); err != nil {
		t.Fatal(err)
	}

	want := "" +
		"bitbucket.org\n" +
		"  ✓ Logged in to bitbucket.org account monalisa (keyring)\n" +
		"  - Email: mona@example.com\n" +
		"  - Git operations protocol: https\n" +
		"  - Token: ATATT************\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestStatusShowToken(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT3xFfGF0secret")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status --show-token"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); !strings.Contains(got, "  - Token: ATATT3xFfGF0secret\n") {
		t.Errorf("token not shown:\n%s", got)
	}
}

func TestStatusInvalidToken(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT3xFfGF0secret")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StatusStringResponse(401, `{"type":"error","error":{"message":"Unauthorized"}}`))

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status")
	if err != cmdutil.ErrSilent {
		t.Fatalf("err = %v, want ErrSilent", err)
	}

	want := "" +
		"bitbucket.org\n" +
		"  X Failed to log in to bitbucket.org account monalisa (keyring)\n" +
		"  - The token in keyring is invalid.\n" +
		"  - To re-authenticate, run: bb auth login\n" +
		"  - To forget about this account, run: bb auth logout\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestStatusNotLoggedIn(t *testing.T) {
	e := cmdtest.New(t)

	err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status")
	if err != cmdutil.ErrSilent {
		t.Fatalf("err = %v, want ErrSilent", err)
	}
	want := "You are not logged into Bitbucket. To log in, run: bb auth login\n"
	if got := e.Stderr.String(); got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

func TestStatusEnvToken(t *testing.T) {
	e := cmdtest.New(t)
	t.Setenv("BB_TOKEN", "ATCTT3xFfGF0access")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status"); err != nil {
		t.Fatal(err)
	}
	if got := e.HTTP.Requests[0].Header.Get("Authorization"); got != "Bearer ATCTT3xFfGF0access" {
		t.Errorf("Authorization = %q, want Bearer token", got)
	}
	want := "" +
		"bitbucket.org\n" +
		"  ✓ Logged in to bitbucket.org account monalisa (BB_TOKEN)\n" +
		"  - Git operations protocol: https\n" +
		"  - Token: ATCTT************\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestStatusMasksLongTokenToFixedWidth(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT"+strings.Repeat("x", 187))
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); !strings.Contains(got, "  - Token: ATATT************\n") {
		t.Errorf("stdout:\n%s", got)
	}
}

func TestStatusEnvTokenFailures(t *testing.T) {
	for _, tt := range []struct {
		name, status, body, detail string
	}{
		{"missing scope", "403",
			`{"type":"error","error":{"message":"Your credentials lack one or more required privilege scopes.","detail":{"required":["read:user:bitbucket"],"granted":["read:ssh-key:bitbucket"]}}}`,
			"  - Failed to check the token: your API token is missing the read:user:bitbucket scope\n" +
				"create a token with it at https://id.atlassian.com/manage-profile/security/api-tokens, then run: bb auth login\n"},
		{"email not matching", "401",
			`{"type":"error","error":{"message":"API token must be used with an atlassian registered email"}}`,
			"  - Failed to check the token: the email doesn't match the Atlassian account that created the API token\n" +
				"use that account's email: set BB_EMAIL, or run bb auth login\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := cmdtest.New(t)
			t.Setenv("BB_TOKEN", "ATATT3xFfGF0secret")
			t.Setenv("BB_EMAIL", "mona@example.com")
			code := 403
			if tt.status == "401" {
				code = 401
			}
			e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StatusStringResponse(code, tt.body))
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status"); err != cmdutil.ErrSilent {
				t.Errorf("err = %v", err)
			}
			want := "bitbucket.org\n  X Failed to log in to bitbucket.org using token (BB_TOKEN)\n" + tt.detail
			if got := e.Stdout.String(); got != want {
				t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
