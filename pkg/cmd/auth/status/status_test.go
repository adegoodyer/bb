package status_test

import (
	"slices"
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
		"  - Active account: true\n" +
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
		"  - Active account: true\n" +
		"  - Email: mona@example.com\n" +
		"  - The token in keyring is invalid.\n" +
		"  - To re-authenticate, run: bb auth login\n" +
		"  - To forget about this account, run: bb auth logout -u mona@example.com\n"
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
		"  - Active account: true\n" +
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
			want := "bitbucket.org\n  X Failed to log in to bitbucket.org using token (BB_TOKEN)\n  - Active account: true\n  - Email: mona@example.com\n" + tt.detail
			if got := e.Stdout.String(); got != want {
				t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestStatusSeveralAccounts(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "Mona Lisa", "mona@home.example", "ATATT-home")
	e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StatusStringResponse(401, `{"type":"error","error":{"message":"Unauthorized"}}`))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status"); err != cmdutil.ErrSilent {
		t.Fatalf("err = %v, want ErrSilent as one token is invalid", err)
	}
	want := "" +
		"bitbucket.org\n" +
		"  ✓ Logged in to bitbucket.org account monalisa (keyring)\n" +
		"  - Active account: true\n" +
		"  - Email: mona@work.example\n" +
		"  - Git operations protocol: https\n" +
		"  - Token: ATATT************\n" +
		"\n" +
		"  X Failed to log in to bitbucket.org account Mona Lisa (keyring)\n" +
		"  - Active account: false\n" +
		"  - Email: mona@home.example\n" +
		"  - The token in keyring is invalid.\n" +
		"  - To re-authenticate, run: bb auth login\n" +
		"  - To forget about this account, run: bb auth logout -u mona@home.example\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
	var checked []string
	for _, r := range e.HTTP.Requests {
		if strings.HasSuffix(r.URL.Path, "/user") {
			email, _, _ := r.BasicAuth()
			checked = append(checked, email)
		}
	}
	if want := []string{"mona@work.example", "mona@home.example"}; !slices.Equal(checked, want) {
		t.Errorf("checked as %q, want %q", checked, want)
	}
}

func TestStatusActiveOnly(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "Mona Lisa", "mona@home.example", "ATATT-home")
	e.Login(t, "Mona Lisa", "mona@work.example", "ATATT-work")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status --active"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); strings.Contains(got, "mona@home.example") {
		t.Errorf("stdout:\n%s", got)
	}
}

// BB_TOKEN is the active account while it's set; stored ones are still listed.
func TestStatusEnvTokenWithStoredAccount(t *testing.T) {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-stored")
	t.Setenv("BB_TOKEN", "ATCTT-env")
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))
	e.HTTP.Register(httpmock.REST("GET", "user"), httpmock.StringResponse(userJSON))

	if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth status"); err != nil {
		t.Fatal(err)
	}
	got := e.Stdout.String()
	if !strings.Contains(got, "(BB_TOKEN)\n  - Active account: true\n") || !strings.Contains(got, "(keyring)\n  - Active account: false\n") {
		t.Errorf("stdout:\n%s", got)
	}
}
