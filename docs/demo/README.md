# Demo recording

- `demo.tape` scripts the terminal session; `task demo` records it to `demo.gif`
- Uses made-up data: `fakeapi/` answers as `api.bitbucket.org` inside the vhs Docker container
  - It writes a throwaway certificate that bb trusts through `SSL_CERT_FILE`
  - bb itself is unmodified; no Bitbucket account or token is involved
- Needs Docker only

```sh
cd ~/src/github.com/adegoodyer/bb
task demo
cd -
```

- To show another command, add its responses to `fakeapi/data.go`; unhandled requests are logged and get a 404
