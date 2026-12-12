package gitcredential_test

import (
	"testing"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
)

func TestGet(t *testing.T) {
	tests := []struct {
		name, input, bbToken, want string
		login                      bool
	}{
		{
			name:  "API token",
			login: true,
			input: "protocol=https\nhost=bitbucket.org\n\n",
			want:  "protocol=https\nhost=bitbucket.org\nusername=x-bitbucket-api-token-auth\npassword=ATATT-secret\n",
		},
		{
			name:  "keeps the username from the remote URL",
			login: true,
			input: "protocol=https\nhost=bitbucket.org\nusername=monalisa\n\n",
			want:  "protocol=https\nhost=bitbucket.org\nusername=monalisa\npassword=ATATT-secret\n",
		},
		{
			name:    "access token from BB_TOKEN",
			bbToken: "ATCTT-access",
			input:   "protocol=https\nhost=bitbucket.org\n",
			want:    "protocol=https\nhost=bitbucket.org\nusername=x-token-auth\npassword=ATCTT-access\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := cmdtest.New(t)
			if tt.login {
				e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
			}
			if tt.bbToken != "" {
				t.Setenv("BB_TOKEN", tt.bbToken)
			}
			e.Stdin.WriteString(tt.input)
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth git-credential get"); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != tt.want {
				t.Errorf("stdout:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestGetOtherHostOrNotLoggedIn(t *testing.T) {
	tests := []struct {
		name, input string
		login       bool
	}{
		{"other host", "protocol=https\nhost=github.com\n", true},
		{"plain http", "protocol=http\nhost=bitbucket.org\n", true},
		{"not logged in", "protocol=https\nhost=bitbucket.org\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := cmdtest.New(t)
			if tt.login {
				e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
			}
			e.Stdin.WriteString(tt.input)
			err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth git-credential get")
			if err != cmdutil.ErrSilent {
				t.Errorf("err = %v, want ErrSilent", err)
			}
			if got := e.Stdout.String(); got != "" {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}

func TestStoreAndEraseAreNoOps(t *testing.T) {
	for _, op := range []string{"store", "erase"} {
		t.Run(op, func(t *testing.T) {
			e := cmdtest.New(t)
			e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
			e.Stdin.WriteString("protocol=https\nhost=bitbucket.org\nusername=x\npassword=y\n")
			if err := cmdtest.Run(root.NewCmdRoot(e.Factory), "auth git-credential "+op); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != "" {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}
