# Contribute to rime

Bugs and ideas are welcome as [issues](https://github.com/vuon9/rime/issues/new/choose). Pull requests are closed for now.

rime is young, and its names and shapes still change a lot. The [license](../LICENSE) lets you change your own copy as you like.

## What helps the most

- **News from Windows and Linux.** rime is tested on macOS only. Run `go run ./cmd/gallery` there and say what you see, also when all of it works.
- **A bug with a way to see it.** Say which system and which version of rime you are on, and add a picture.
- **Something your app needs and rime lacks.** Say what the screen is for and what is missing. A part has to be useful to more than one app. Look through [the components](https://rimeui.dev/docs/components/) first, because many needs are an option on a part that is there.

Report a security problem [in private](SECURITY.md), not as an issue. The [code of conduct](CODE_OF_CONDUCT.md) holds in issues and pull requests.

## Run rime from its code

You need Go 1.26 or later, and what [Gio needs on your system](https://gioui.org/doc/install).

```bash
git clone https://github.com/vuon9/rime
cd rime
go run ./cmd/gallery
go test . ./cmd/... ./site/... ./internal/...
```

[AGENTS.md](../AGENTS.md) has the rest, for people and for coding agents: where things are, how rime looks, how to add or change a part, and what to run before you finish.

## For collaborators

Only collaborators can open a pull request. [AGENTS.md](../AGENTS.md) has the rules for it. In short:

- Run the checks under "Build and check", and look at the gallery in dark and light and in every size. Pull requests have no CI.
- Sign the commits.
- Publish the "What changed" report on the pull request.
