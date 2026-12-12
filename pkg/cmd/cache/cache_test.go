package cache_test

import (
	"errors"
	"testing"
	"time"

	"github.com/adegoodyer/bb/pkg/cmd/root"
	"github.com/adegoodyer/bb/pkg/cmdtest"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/httpmock"
)

const cachesPath = "repositories/acme/widgets/pipelines-config/caches"

func caches(created time.Time) string {
	ts := func(d time.Duration) string { return created.Add(d).Format(time.RFC3339) }
	return `{"values":[
		{"uuid":"{c1}","name":"go-mod","path":"~/go/pkg/mod","file_size_bytes":1572864,"created_on":"` + ts(0) + `"},
		{"uuid":"{c2}","name":"node","path":"node_modules","file_size_bytes":512,"created_on":"` + ts(time.Hour) + `"},
		{"uuid":"{c3}","name":"go-mod","path":"~/go/pkg/mod","file_size_bytes":3145728,"created_on":"` + ts(-time.Hour) + `"}
	]}`
}

var created = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func setup(t *testing.T, body string) *cmdtest.Env {
	e := cmdtest.New(t)
	e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
	e.HTTP.Register(httpmock.REST("GET", cachesPath), httpmock.StringResponse(body))
	return e
}

func run(e *cmdtest.Env, args ...string) error {
	return cmdtest.RunArgs(root.NewCmdRoot(e.Factory), append(append([]string{"cache"}, args...), "-R", "acme/widgets")...)
}

func TestListPiped(t *testing.T) {
	e := setup(t, caches(created))
	if err := run(e, "list"); err != nil {
		t.Fatal(err)
	}
	want := "c2\tnode\tnode_modules\t512 B\t2026-12-01T11:00:00Z\n" +
		"c1\tgo-mod\t~/go/pkg/mod\t1.50 MiB\t2026-12-01T10:00:00Z\n" +
		"c3\tgo-mod\t~/go/pkg/mod\t3.00 MiB\t2026-12-01T09:00:00Z\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%q\nwant:\n%q", got, want)
	}
}

func TestListTTY(t *testing.T) {
	e := setup(t, caches(time.Now().Add(-49*time.Hour))).TTY()
	if err := run(e, "list", "-L", "2"); err != nil {
		t.Fatal(err)
	}
	want := "\nShowing 2 of 3 caches in acme/widgets\n\n" +
		"ID  KEY     PATH          SIZE      CREATED\n" +
		"c2  node    node_modules  512 B     about 2 days ago\n" +
		"c1  go-mod  ~/go/pkg/mod  1.50 MiB  about 2 days ago\n"
	if got := e.Stdout.String(); got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}
}

func TestListFiltersAndSort(t *testing.T) {
	e := setup(t, caches(created))
	if err := run(e, "list", "-k", "go", "--sort", "size_in_bytes", "--order", "asc", "--json", "id,key,sizeInBytes", "--jq", ".[].id"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "c1\nc3\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestListErrors(t *testing.T) {
	t.Run("no caches", func(t *testing.T) {
		e := setup(t, `{"values":[]}`)
		err := run(e, "list")
		var noResults cmdutil.NoResultsError
		if !errors.As(err, &noResults) || err.Error() != "no caches found in acme/widgets" {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("last accessed", func(t *testing.T) {
		e := cmdtest.New(t)
		e.Login(t, "monalisa", "mona@example.com", "ATATT-secret")
		err := run(e, "list", "--sort", "last_accessed_at")
		want := "`--sort last_accessed_at` is not supported: Bitbucket doesn't record when caches were last used"
		if err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name, args, path, query, want string
	}{
		{"by key", "go-mod", cachesPath, "go-mod", "✓ Deleted 2 caches from acme/widgets\n"},
		{"by id", "c2", cachesPath + "/{c2}", "", "✓ Deleted 1 cache from acme/widgets\n"},
		{"by braced id", "{c2}", cachesPath + "/{c2}", "", "✓ Deleted 1 cache from acme/widgets\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setup(t, caches(created)).TTY()
			q := map[string]string{}
			if tt.query != "" {
				q["name"] = tt.query
			}
			e.HTTP.Register(httpmock.QueryMatcher("DELETE", tt.path, q), httpmock.StatusStringResponse(204, ""))
			if err := run(e, "delete", tt.args); err != nil {
				t.Fatal(err)
			}
			if got := e.Stdout.String(); got != tt.want {
				t.Errorf("stdout = %q", got)
			}
		})
	}
}

func TestDeleteAll(t *testing.T) {
	e := setup(t, caches(created)).TTY()
	e.HTTP.Register(httpmock.QueryMatcher("DELETE", cachesPath, map[string]string{"name": "node"}), httpmock.StatusStringResponse(204, ""))
	e.HTTP.Register(httpmock.QueryMatcher("DELETE", cachesPath, map[string]string{"name": "go-mod"}), httpmock.StatusStringResponse(204, ""))
	if err := run(e, "delete", "--all"); err != nil {
		t.Fatal(err)
	}
	if got := e.Stdout.String(); got != "✓ Deleted 3 caches from acme/widgets\n" {
		t.Errorf("stdout = %q", got)
	}
}

func TestDeleteErrors(t *testing.T) {
	t.Run("not found", func(t *testing.T) {
		e := setup(t, caches(created))
		err := run(e, "delete", "nope")
		if want := `could not find a cache matching "nope" in acme/widgets`; err == nil || err.Error() != want {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("all with none", func(t *testing.T) {
		e := setup(t, `{"values":[]}`)
		if err := run(e, "delete", "--all"); err == nil || err.Error() != "no caches to delete" {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("all with none, succeed", func(t *testing.T) {
		e := setup(t, `{"values":[]}`)
		if err := run(e, "delete", "--all", "--succeed-on-no-caches"); err != nil {
			t.Errorf("err = %v", err)
		}
	})
}
