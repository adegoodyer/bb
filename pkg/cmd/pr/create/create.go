// Package create is `bb pr create`.
package create

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	"github.com/adegoodyer/bb/internal/config"
	"github.com/adegoodyer/bb/internal/git"
	"github.com/adegoodyer/bb/pkg/cmd/pr/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func(workspace string) (*http.Client, error)
	Config     func() (*config.Config, error)
	BaseRepo   func() (bbrepo.Repo, error)
	GitClient  *git.Client
	Prompter   cmdutil.Prompter
	Browser    cmdutil.Browser

	Title              string
	Body               string
	BodyFile           string
	BodyProvided       bool
	Base               string
	Head               string
	Reviewers          []string
	NoDefaultReviewers bool
	Draft              bool
	CloseSourceBranch  bool
	Fill               bool
	FillFirst          bool
	FillVerbose        bool
	Editor             bool
	DryRun             bool
	Web                bool
}

func NewCmdCreate(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, Config: f.Config, BaseRepo: f.BaseRepo,
		GitClient: f.GitClient, Prompter: f.Prompter, Browser: f.Browser}
	cmd := &cobra.Command{
		Use:     "create",
		Aliases: []string{"new"},
		Short:   "Create a pull request",
		Long: heredoc.Doc(`
			Create a pull request on Bitbucket.

			When the current branch isn't fully pushed to a git remote, bb pushes it first. If
			several remotes could take it, you are asked which one to use. Use ` + "`--head`" + ` to
			skip pushing and use a branch that already exists on Bitbucket.

			The base branch defaults to the repository's main branch; change it with ` + "`--base`" + `.

			` + "`--fill`" + ` takes the title and description from the commits on the branch: with one
			commit, its subject and body; with several, the branch name and a list of subjects.

			The repository's default reviewers are added, as on bitbucket.org, unless
			` + "`--no-default-reviewers`" + ` is used. The author is never added as a reviewer.
		`),
		Example: heredoc.Doc(`
			$ bb pr create --title "The bug is fixed" --body "Everything works again"
			$ bb pr create --reviewer monalisa --reviewer "Octo Cat"
			$ bb pr create --base develop --head monalisa:feature
			$ bb pr create --fill --draft
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.BodyProvided = cmd.Flags().Changed("body") || opts.BodyFile != ""
			fill := opts.Fill || opts.FillFirst || opts.FillVerbose
			if err := cmdutil.MutuallyExclusive("specify only one of `--fill`, `--fill-first` or `--fill-verbose`",
				opts.Fill, opts.FillFirst, opts.FillVerbose); err != nil {
				return err
			}
			if err := cmdutil.MutuallyExclusive("specify only one of `--body` or `--body-file`",
				cmd.Flags().Changed("body"), opts.BodyFile != ""); err != nil {
				return err
			}
			if !opts.IO.CanPrompt() && !opts.Web && !opts.Editor && !fill && (opts.Title == "" || !opts.BodyProvided) {
				return cmdutil.FlagErrorf("must provide `--title` and `--body` (or `--fill`, `--fill-first` or `--fill-verbose`) when not running interactively")
			}
			if opts.BodyFile != "" {
				b, err := readBodyFile(opts.BodyFile, opts.IO)
				if err != nil {
					return err
				}
				opts.Body = b
			}
			if runF != nil {
				return runF(opts)
			}
			return createRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&opts.Title, "title", "t", "", "Title for the pull request")
	fl.StringVarP(&opts.Body, "body", "b", "", "Body for the pull request")
	fl.StringVarP(&opts.BodyFile, "body-file", "F", "", "Read body text from `file` (use \"-\" to read from standard input)")
	fl.StringVarP(&opts.Base, "base", "B", "", "The `branch` into which you want your code merged")
	fl.StringVarP(&opts.Head, "head", "H", "", "The `branch` that contains commits for your pull request (default [current branch])")
	fl.StringSliceVarP(&opts.Reviewers, "reviewer", "r", nil, "Request reviews from people by nickname, display name or {uuid}")
	fl.BoolVar(&opts.NoDefaultReviewers, "no-default-reviewers", false, "Do not add the repository's default reviewers")
	fl.BoolVarP(&opts.Draft, "draft", "d", false, "Mark pull request as a draft")
	fl.BoolVar(&opts.CloseSourceBranch, "close-source-branch", false, "Delete the source branch when the pull request is merged")
	fl.BoolVarP(&opts.Fill, "fill", "f", false, "Use commit info for title and body")
	fl.BoolVar(&opts.FillFirst, "fill-first", false, "Use first commit info for title and body")
	fl.BoolVar(&opts.FillVerbose, "fill-verbose", false, "Use commits msg+body for description")
	fl.BoolVarP(&opts.Editor, "editor", "e", false, "Skip prompts and open the text editor to write the title and body in. The first line is the title and the remaining text is the body.")
	fl.BoolVar(&opts.DryRun, "dry-run", false, "Print details instead of creating the PR")
	fl.BoolVarP(&opts.Web, "web", "w", false, "Open the web browser to create a pull request")
	_ = cmd.RegisterFlagCompletionFunc("base", cmdutil.CompleteBranches(f))
	_ = cmd.RegisterFlagCompletionFunc("head", cmdutil.CompleteBranches(f))
	return cmd
}

// state is everything worked out before the PR is created.
type state struct {
	baseRepo   bbrepo.Repo
	headRepo   bbrepo.Repo
	head       string
	base       string
	pushRemote string // "" when nothing needs pushing
	reviewers  []bitbucket.Account
}

func createRun(ctx context.Context, opts *Options) error {
	cfg, err := opts.Config()
	if err != nil {
		return err
	}
	baseRepo, err := opts.BaseRepo()
	if err != nil {
		return err
	}
	httpClient, err := opts.HttpClient(baseRepo.Workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	st, err := resolveBranches(ctx, opts, client, baseRepo)
	if err != nil {
		return err
	}

	if opts.Web {
		return openWeb(ctx, opts, st)
	}

	existing, _, err := client.ListPullRequests(ctx, st.baseRepo.Workspace, st.baseRepo.Name, fmt.Sprintf(
		`source.branch.name = %s AND destination.branch.name = %s AND state = "OPEN"`, strconv.Quote(st.head), strconv.Quote(st.base)), 1)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return fmt.Errorf("a pull request for branch %q into branch %q already exists:\n%s", st.head, st.base, existing[0].Links.HTML.Href)
	}

	if err := fillText(ctx, opts, cfg, st); err != nil {
		return err
	}
	if st.reviewers, err = resolveReviewers(ctx, opts, client, st.baseRepo); err != nil {
		return err
	}
	if opts.DryRun {
		printDryRun(opts, st)
		return nil
	}

	if opts.IO.CanPrompt() && !opts.Editor && (opts.Title == "" || !opts.BodyProvided) {
		choices := []string{"Submit", "Submit as draft", "Continue in browser", "Cancel"}
		i, err := opts.Prompter.Select("What's next?", choices[0], choices)
		if err != nil {
			return err
		}
		switch choices[i] {
		case "Submit as draft":
			opts.Draft = true
		case "Continue in browser":
			return openWeb(ctx, opts, st)
		case "Cancel":
			return cmdutil.ErrCancel
		}
	}

	if err := push(ctx, opts, st); err != nil {
		return err
	}
	if opts.IO.IsStderrTTY() {
		kind := "pull request"
		if opts.Draft {
			kind = "draft pull request"
		}
		fmt.Fprintf(opts.IO.ErrOut, "\nCreating %s for %s into %s in %s\n\n", kind,
			opts.IO.ColorScheme().Cyan(st.head), opts.IO.ColorScheme().Cyan(st.base), st.baseRepo.FullName())
	}

	source := map[string]any{"branch": map[string]any{"name": st.head}}
	if !st.headRepo.Equal(st.baseRepo) {
		source["repository"] = map[string]any{"full_name": st.headRepo.FullName()}
	}
	reviewers := make([]map[string]any, len(st.reviewers))
	for i, r := range st.reviewers {
		reviewers[i] = map[string]any{"uuid": r.UUID}
	}
	pr, err := client.CreatePullRequest(ctx, st.baseRepo.Workspace, st.baseRepo.Name, map[string]any{
		"title":               opts.Title,
		"description":         opts.Body,
		"source":              source,
		"destination":         map[string]any{"branch": map[string]any{"name": st.base}},
		"reviewers":           reviewers,
		"draft":               opts.Draft,
		"close_source_branch": opts.CloseSourceBranch,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(opts.IO.Out, pr.Links.HTML.Href)
	return nil
}

// resolveBranches works out head and base, and whether and where to push.
func resolveBranches(ctx context.Context, opts *Options, client *bitbucket.Client, baseRepo bbrepo.Repo) (*state, error) {
	var err error
	st := &state{baseRepo: baseRepo, headRepo: baseRepo, base: opts.Base}

	if opts.Head != "" {
		// "workspace:branch" names a branch in another repository (a fork) with the same slug.
		if ws, branch, ok := strings.Cut(opts.Head, ":"); ok {
			st.headRepo, st.head = bbrepo.New(ws, baseRepo.Name), branch
		} else {
			st.head = opts.Head
		}
	} else {
		if st.head, err = opts.GitClient.CurrentBranch(ctx); err != nil {
			return nil, err
		}
		if err := choosePushTarget(ctx, opts, st); err != nil {
			return nil, err
		}
	}

	if st.base == "" {
		repo, err := client.GetRepository(ctx, baseRepo.Workspace, baseRepo.Name)
		if err != nil {
			return nil, err
		}
		st.base = repo.DefaultBranch()
	}
	if st.head == st.base && st.headRepo.Equal(st.baseRepo) {
		return nil, fmt.Errorf("must be on a branch other than %q to create a pull request, or use --head", st.base)
	}
	return st, nil
}

// choosePushTarget leaves pushRemote empty when the branch is already pushed and up to date.
func choosePushTarget(ctx context.Context, opts *Options, st *state) error {
	g := opts.GitClient
	remotes, err := cmdutil.BitbucketRemotes(ctx, g)
	if err != nil {
		return err
	}
	if upstream := g.Upstream(ctx, st.head); upstream != "" {
		remoteName, _, _ := strings.Cut(upstream, "/")
		for _, r := range remotes {
			if r.Name == remoteName {
				st.headRepo = r.Repo
				if g.RevParse(ctx, "HEAD") != g.RevParse(ctx, upstream) {
					st.pushRemote = r.Name
				}
				return nil
			}
		}
	}
	if len(remotes) == 0 {
		return errors.New("no git remote points to bitbucket.org; push the branch yourself and use --head")
	}
	chosen := remotes[0]
	for _, r := range remotes {
		if r.Repo.Equal(st.baseRepo) {
			chosen = r
			break
		}
	}
	if repos := cmdutil.DistinctRepos(remotes); len(repos) > 1 && opts.IO.CanPrompt() {
		names := make([]string, len(repos))
		for i, r := range repos {
			names[i] = r.FullName()
		}
		i, err := opts.Prompter.Select(fmt.Sprintf("Where should we push the '%s' branch?", st.head), chosen.Repo.FullName(), names)
		if err != nil {
			return err
		}
		for _, r := range remotes {
			if r.Repo.Equal(repos[i]) {
				chosen = r
				break
			}
		}
	}
	st.headRepo, st.pushRemote = chosen.Repo, chosen.Name
	return nil
}

func push(ctx context.Context, opts *Options, st *state) error {
	if st.pushRemote == "" {
		return nil
	}
	return opts.GitClient.Run(ctx, "push", "--set-upstream", st.pushRemote, "HEAD:refs/heads/"+st.head)
}

func openWeb(ctx context.Context, opts *Options, st *state) error {
	if err := push(ctx, opts, st); err != nil {
		return err
	}
	source := st.head
	if !st.headRepo.Equal(st.baseRepo) {
		source = st.headRepo.FullName() + "::" + st.head
	}
	u := st.baseRepo.URL() + "/pull-requests/new?" + url.Values{"source": {source}, "dest": {st.base}}.Encode()
	if opts.IO.IsStderrTTY() {
		fmt.Fprintf(opts.IO.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(strings.SplitN(u, "?", 2)[0], "https://"))
	}
	return opts.Browser.Browse(u)
}

// fillText sets the title and body from flags, commits, the editor or prompts.
func fillText(ctx context.Context, opts *Options, cfg *config.Config, st *state) error {
	defaultTitle, defaultBody := "", ""
	if commits, err := branchCommits(ctx, opts, st); err == nil && len(commits) > 0 {
		defaultTitle, defaultBody = fromCommits(commits, st.head, opts)
	}

	switch {
	case opts.Fill || opts.FillFirst || opts.FillVerbose:
		if opts.Title == "" {
			opts.Title = defaultTitle
		}
		if !opts.BodyProvided {
			opts.Body = defaultBody
		}
	case opts.Editor:
		initial := defaultTitle + "\n\n" + defaultBody
		if opts.Title != "" || opts.BodyProvided {
			initial = opts.Title + "\n\n" + opts.Body
		}
		text, err := cmdutil.EditText(opts.IO, cmdutil.EditorCommand(cfg), initial)
		if err != nil {
			return err
		}
		title, body, _ := strings.Cut(strings.TrimSpace(text), "\n")
		opts.Title, opts.Body = strings.TrimSpace(title), strings.TrimSpace(body)
	case opts.IO.CanPrompt():
		if opts.Title == "" {
			title, err := opts.Prompter.Input("Title", defaultTitle)
			if err != nil {
				return err
			}
			opts.Title = title
		}
		if !opts.BodyProvided {
			choices := []string{"Open an editor", "Skip"}
			i, err := opts.Prompter.Select("Body", choices[0], choices)
			if err != nil {
				return err
			}
			opts.Body = defaultBody
			if i == 0 {
				text, err := cmdutil.EditText(opts.IO, cmdutil.EditorCommand(cfg), defaultBody)
				if err != nil {
					return err
				}
				opts.Body = strings.TrimSpace(text)
			}
		}
	}
	if strings.TrimSpace(opts.Title) == "" {
		return errors.New("pull request title must not be blank")
	}
	return nil
}

// branchCommits lists commits on head that aren't on the base branch's remote ref.
func branchCommits(ctx context.Context, opts *Options, st *state) ([]git.Commit, error) {
	remotes, err := cmdutil.BitbucketRemotes(ctx, opts.GitClient)
	if err != nil {
		return nil, err
	}
	for _, r := range remotes {
		if r.Repo.Equal(st.baseRepo) {
			return opts.GitClient.Commits(ctx, fmt.Sprintf("refs/remotes/%s/%s..HEAD", r.Name, st.base))
		}
	}
	return nil, errors.New("no remote for the base repository")
}

func fromCommits(commits []git.Commit, branch string, opts *Options) (string, string) {
	switch {
	case opts.FillFirst || len(commits) == 1:
		return commits[0].Subject, commits[0].Body
	case opts.FillVerbose:
		var parts []string
		for _, c := range commits {
			parts = append(parts, strings.TrimSpace(c.Subject+"\n\n"+c.Body))
		}
		return humanize(branch), strings.Join(parts, "\n\n")
	}
	var lines []string
	for _, c := range commits {
		lines = append(lines, "- "+c.Subject)
	}
	return humanize(branch), strings.Join(lines, "\n")
}

// humanize turns "fix-the_thing" into "Fix the thing", as gh does for titles.
func humanize(branch string) string {
	s := strings.NewReplacer("-", " ", "_", " ").Replace(branch)
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func resolveReviewers(ctx context.Context, opts *Options, client *bitbucket.Client, repo bbrepo.Repo) ([]bitbucket.Account, error) {
	var out []bitbucket.Account
	seen := map[string]bool{}
	add := func(a bitbucket.Account) {
		if !seen[a.UUID] {
			seen[a.UUID] = true
			out = append(out, a)
		}
	}
	for _, who := range opts.Reviewers {
		a, err := shared.ResolveUser(ctx, client, repo.Workspace, who)
		if err != nil {
			return nil, err
		}
		add(a)
	}
	if opts.NoDefaultReviewers {
		return out, nil
	}
	me, err := client.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	defaults, err := client.EffectiveDefaultReviewers(ctx, repo.Workspace, repo.Name)
	if err != nil {
		return nil, err
	}
	for _, d := range defaults {
		if d.UUID != me.UUID {
			add(d)
		}
	}
	return out, nil
}

func printDryRun(opts *Options, st *state) {
	names := make([]string, len(st.reviewers))
	for i, r := range st.reviewers {
		names[i] = r.Nickname
	}
	out := opts.IO.Out
	fmt.Fprintf(out, "title:\t%s\n", opts.Title)
	fmt.Fprintf(out, "draft:\t%t\n", opts.Draft)
	fmt.Fprintf(out, "base:\t%s\n", st.base)
	fmt.Fprintf(out, "head:\t%s\n", st.head)
	fmt.Fprintf(out, "reviewers:\t%s\n", strings.Join(names, ", "))
	fmt.Fprintf(out, "body:\n%s\n", opts.Body)
}

func readBodyFile(path string, ios *iostreams.IOStreams) (string, error) {
	var b []byte
	var err error
	if path == "-" {
		b, err = io.ReadAll(ios.In)
	} else {
		b, err = os.ReadFile(path)
	}
	return string(b), err
}
