// Package view is `bb run view`.
package view

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/adegoodyer/bb/internal/bbrepo"
	"github.com/adegoodyer/bb/internal/bitbucket"
	runshared "github.com/adegoodyer/bb/pkg/cmd/run/shared"
	"github.com/adegoodyer/bb/pkg/cmdutil"
	"github.com/adegoodyer/bb/pkg/iostreams"
	"github.com/cli/go-gh/v2/pkg/text"
	"github.com/spf13/cobra"
)

type Options struct {
	IO         *iostreams.IOStreams
	HttpClient func(workspace string) (*http.Client, error)
	BaseRepo   func() (bbrepo.Repo, error)
	Prompter   cmdutil.Prompter
	Browser    cmdutil.Browser
	Now        func() time.Time

	RunID      string
	Job        string
	Log        bool
	LogFailed  bool
	ExitStatus bool
	Web        bool
	Exporter   *cmdutil.Exporter
}

func NewCmdView(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f.IOStreams, HttpClient: f.HttpClient, BaseRepo: f.BaseRepo, Prompter: f.Prompter, Browser: f.Browser, Now: time.Now}
	cmd := &cobra.Command{
		Use:   "view [<run-id>]",
		Short: "View a summary of a pipeline run",
		Long: heredoc.Doc(`
			View a summary of a pipeline run and its steps.

			A run can be given as its build number ("42" or "#42"), its URL or its {uuid}.
		`),
		Example: heredoc.Doc(`
			# Interactively select a run to view
			$ bb run view

			# View a specific run
			$ bb run view 42

			# View the full log of the failed steps
			$ bb run view 42 --log-failed

			# Exit non-zero if the run failed
			$ bb run view 42 --exit-status && echo "run passed"
		`),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.RunID = args[0]
			}
			if opts.RunID == "" && !opts.IO.CanPrompt() {
				return cmdutil.FlagErrorf("run ID required when not running interactively")
			}
			if err := cmdutil.MutuallyExclusive("specify only one of `--log` or `--log-failed`", opts.Log, opts.LogFailed); err != nil {
				return err
			}
			if runF != nil {
				return runF(opts)
			}
			return viewRun(cmd.Context(), opts)
		},
	}
	fl := cmd.Flags()
	fl.StringVarP(&opts.Job, "job", "j", "", "View a specific step by `name` or {uuid}")
	fl.BoolVar(&opts.Log, "log", false, "View full log for the run or a specific step")
	fl.BoolVar(&opts.LogFailed, "log-failed", false, "View the log for any failed steps in the run")
	fl.BoolVar(&opts.ExitStatus, "exit-status", false, "Exit with non-zero status if the run failed")
	fl.BoolVarP(&opts.Web, "web", "w", false, "Open run in the browser")
	cmdutil.AddJSONFlags(cmd, &opts.Exporter, bitbucket.RunFields)
	return cmd
}

func viewRun(ctx context.Context, opts *Options) error {
	repo, err := opts.BaseRepo()
	if err != nil {
		return err
	}
	httpClient, err := opts.HttpClient(repo.Workspace)
	if err != nil {
		return err
	}
	client := bitbucket.NewClient(httpClient)
	cs := opts.IO.ColorScheme()

	var run *bitbucket.Pipeline
	if opts.RunID == "" {
		run, err = runshared.SelectRun(ctx, client, repo, opts.Prompter, cs)
	} else {
		run, err = runshared.FindRun(ctx, client, repo, opts.RunID)
	}
	if err != nil {
		return err
	}
	runURL := bitbucket.RunURL(repo.Workspace, repo.Name, run.BuildNumber)
	if opts.Web {
		if opts.IO.IsStderrTTY() {
			fmt.Fprintf(opts.IO.ErrOut, "Opening %s in your browser.\n", strings.TrimPrefix(runURL, "https://"))
		}
		return opts.Browser.Browse(runURL)
	}

	needSteps := opts.Exporter == nil || contains(opts.Exporter.Fields(), "jobs")
	if needSteps {
		if run.Steps, err = client.PipelineSteps(ctx, repo.Workspace, repo.Name, run.UUID); err != nil {
			return err
		}
	}
	if opts.Exporter != nil {
		return opts.Exporter.Write(opts.IO, bitbucket.PipelineExport{Pipeline: run, Workspace: repo.Workspace, Slug: repo.Name})
	}

	steps := run.Steps
	if opts.Job != "" {
		step, err := findStep(run, opts.Job)
		if err != nil {
			return err
		}
		steps = []bitbucket.PipelineStep{*step}
	}

	if opts.Log || opts.LogFailed {
		if err := opts.IO.StartPager(); err != nil {
			fmt.Fprintf(opts.IO.ErrOut, "failed to start pager: %v\n", err)
		}
		defer opts.IO.StopPager()
		for _, s := range steps {
			if _, conclusion := s.GHStatus(); opts.LogFailed && conclusion != "failure" {
				continue
			}
			log, err := client.StepLog(ctx, repo.Workspace, repo.Name, run.UUID, s.UUID)
			if err != nil {
				return err
			}
			sc := bufio.NewScanner(bytes.NewReader(log))
			sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
			for sc.Scan() {
				fmt.Fprintf(opts.IO.Out, "%s\t%s\n", cs.Bold(s.Name), sc.Text())
			}
		}
		return exitStatus(opts, run)
	}

	out := opts.IO.Out
	status, conclusion := run.GHStatus()
	mark, color := runshared.Symbol(cs, status, conclusion)
	fmt.Fprintf(out, "\n%s %s %s · %s\n", color(mark), cs.Cyan(run.Branch()), cs.Bold(run.Name()), cs.Muted(fmt.Sprintf("#%d", run.BuildNumber)))
	fmt.Fprintf(out, "Triggered via %s %s\n\n", run.Event(), text.RelativeTimeAgo(opts.Now(), run.CreatedOn))
	fmt.Fprintln(out, cs.Bold("STEPS"))
	for _, s := range steps {
		st, c := s.GHStatus()
		m, col := runshared.Symbol(cs, st, c)
		fmt.Fprintf(out, "%s %s%s\n", col(m), s.Name, stepDuration(&s, opts.Now()))
	}
	fmt.Fprintln(out)
	if opts.Job == "" {
		fmt.Fprintf(out, "For more information about a step, try: bb run view %d --job=<step name>\n", run.BuildNumber)
	}
	fmt.Fprintln(out, cs.Muted("View this run on Bitbucket: "+runURL))
	return exitStatus(opts, run)
}

func exitStatus(opts *Options, run *bitbucket.Pipeline) error {
	if !opts.ExitStatus {
		return nil
	}
	if status, conclusion := run.GHStatus(); status == "completed" && conclusion != "success" {
		return cmdutil.ErrSilent
	}
	return nil
}

func stepDuration(s *bitbucket.PipelineStep, now time.Time) string {
	switch {
	case s.StartedOn == nil:
		return ""
	case s.CompletedOn != nil:
		return " in " + s.CompletedOn.Sub(*s.StartedOn).Round(time.Second).String()
	}
	return " (running for " + now.Sub(*s.StartedOn).Round(time.Second).String() + ")"
}

func findStep(run *bitbucket.Pipeline, job string) (*bitbucket.PipelineStep, error) {
	var names []string
	for i := range run.Steps {
		s := &run.Steps[i]
		if s.UUID == job || strings.EqualFold(s.Name, job) {
			return s, nil
		}
		names = append(names, s.Name)
	}
	return nil, fmt.Errorf("no step named %q in run #%d; steps: %s", job, run.BuildNumber, strings.Join(names, ", "))
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
