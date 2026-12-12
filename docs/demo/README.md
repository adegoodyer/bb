# Demo recording

- `demo.tape` scripts the terminal session; `task demo` records it to `demo.gif`
- Record against a personal demo workspace, never a work one - the GIF is public
- Needs [vhs](https://github.com/charmbracelet/vhs) (with ttyd and ffmpeg) and bb logged in to the demo account

```sh
cd ~/src/github.com/adegoodyer/bb
BB_DEMO_REPO=your-workspace/demo-repo BB_DEMO_PR=1 task demo
cd -
```

- The demo repo needs at least one open PR with a pipeline run, so `pr checks` and `run list` have output
