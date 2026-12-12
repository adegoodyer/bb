// Package shared holds helpers used by several pr subcommands.
package shared

import (
	"context"
	"fmt"
	"strings"

	"github.com/adegoodyer/bb/internal/bitbucket"
)

// ResolveUser turns "@me", a nickname, a display name, an account ID or a {uuid}
// into a workspace member. Name matches are case-insensitive.
func ResolveUser(ctx context.Context, client *bitbucket.Client, workspace, who string) (bitbucket.Account, error) {
	if who == "@me" {
		u, err := client.CurrentUser(ctx)
		if err != nil {
			return bitbucket.Account{}, err
		}
		return bitbucket.Account{UUID: u.UUID, AccountID: u.AccountID, Nickname: u.Nickname, DisplayName: u.DisplayName}, nil
	}
	members, err := client.WorkspaceMembers(ctx, workspace)
	if err != nil {
		return bitbucket.Account{}, err
	}
	var matches []bitbucket.Account
	for _, m := range members {
		if m.UUID == who || m.AccountID == who {
			return m, nil
		}
		if strings.EqualFold(m.Nickname, who) || strings.EqualFold(m.DisplayName, who) {
			matches = append(matches, m)
		}
	}
	switch len(matches) {
	case 0:
		return bitbucket.Account{}, fmt.Errorf("no member of workspace %s matches %q", workspace, who)
	case 1:
		return matches[0], nil
	}
	var list []string
	for _, m := range matches {
		list = append(list, fmt.Sprintf("  %s (%s) %s", m.DisplayName, m.Nickname, m.UUID))
	}
	return bitbucket.Account{}, fmt.Errorf("%q matches more than one member of %s; use one of these {uuid} values:\n%s",
		who, workspace, strings.Join(list, "\n"))
}

func itoa(i int) string { return fmt.Sprint(i) }
