# ascii-live

Curl-based terminal animations, plus a browser edition published to GitHub Pages.

**Browser edition:** <https://ascii.guezennec.dev/>

```bash
curl ascii.live/parrot
```

<img src="./demo.gif" width="400"/>

This is a fork of [`hugomd/ascii-live`](https://github.com/hugomd/ascii-live), which is itself
a follow up to [`parrot.live`](https://github.com/hugomd/parrot.live). New animations are
welcome! 🎉

## Browser edition

The static site in [`docs`](./docs) plays **the exact frames the curl server streams** — it is
not a reimplementation. [`cmd/export-frames`](./cmd/export-frames) walks `frames.FrameMap` and
writes one JSON file per animation into `docs/frames/`, and the page renders them with a small
ANSI parser (24-bit colour included).

Generate the data and preview it locally:

```bash
go run ./cmd/export-frames -out docs/frames
python3 -m http.server -d docs 8000   # then open http://localhost:8000
```

Every animation also gets a deep link, so
<https://ascii.guezennec.dev/bomb> opens the viewer with `bomb` playing.

Everything the exporter writes is generated and git-ignored (it keeps `docs/.gitignore` in sync
itself), and the [Pages workflow](./.github/workflows/pages.yml) regenerates it on every deploy.
Adding a frame to `frames/` is all it takes for the site to pick it up.

### Streaming to curl on the Pages domain

Pages serves static files; it cannot hold a connection open and write a frame every 70ms. The
Cloudflare Worker in [`worker/`](./worker) does that part: it runs on a route in front of Pages,
and when the client is `curl` it streams the animation, exactly as the Go server would.
Everyone else gets the Pages site untouched.

```bash
curl ascii.guezennec.dev/parrot
curl ascii.guezennec.dev/list
```

It reads the `.stream` files the exporter publishes next to each JSON payload (every frame
pre-wrapped with the clear-screen sequence, NUL-separated), so it has nothing to parse and stays
within the free plan's CPU budget. New frames reach it with the next Pages deploy.

Deploying it needs the `ascii` DNS record **proxied** (orange cloud), SSL/TLS mode
**Full (strict)**, then:

```bash
cd worker
npx wrangler login
npx wrangler deploy
```

To try it locally, serve `docs/` and point the Worker at it:

```bash
python3 -m http.server -d docs 8000 &
cd worker && npx wrangler dev --var ORIGIN:http://localhost:8000
curl localhost:8787/parrot
```

To enable publishing on your own fork: **Settings → Pages → Source: GitHub Actions**, then push
to `master` or run **Deploy GitHub Pages** from the Actions tab.

Animations generated per request (such as `clock`) have no frames to export and do
not appear in the browser edition.

## Running locally

The Go toolchain can be managed by [Hermit](https://github.com/cashapp/hermit) (inherited from
upstream, which pins Go 1.17). CI and the Docker image use Go 1.22.

```bash
source bin/activate-hermit   # optional
go run main.go        # serves on :8080
curl localhost:8080/parrot
```

## Running in Docker

Images are published to the GitHub Container Registry by
[the CI workflow](./.github/workflows/main.yml):

```bash
docker run -p 8080:8080 ghcr.io/blasterwhite/ascii-live:latest
```

A Kubernetes manifest lives in [`deployment/`](./deployment/deployment.yml). Set the ingress
host to a domain you own before applying it.

Any host that runs a container works — Fly.io, Render, Railway, a VPS. Once it is up, `curl
your-host/bomb` streams the animation the way `ascii.live` does.

## Adding frames

* [Fork this repository](https://github.com/BlasterWhite/ascii-live/fork)
* Create a new frame file in [`/frames`](./frames), named after your animation, e.g. `parrot.go`
* Inside your new file, create an exported list of frames, e.g.

```Golang
package frames

// This is the value stored in the FrameMap
var MyAnimation = DefaultFrameType(myAnimationFrames)

var myAnimationFrames = []string{
  `Frame1`,
  `Frame2`,
  `Frame3`,
}
```

* In [`./frames/frames.go`](./frames/frames.go), add your animation to the `FrameMap`
* Commit and push your changes, and make a PR! If this is your first time making a PR, [check GitHub's help page on the topic](https://help.github.com/en/github/collaborating-with-issues-and-pull-requests/creating-a-pull-request)

## Frame Contributions

Here's a list of lovely people who have contributed frames to this project:

| Contributor                                      | Frame File                                    | Repository                                                      |
|--------------------------------------------------|-----------------------------------------------|-----------------------------------------------------------------|
| [hexrcs](https://github.com/hexrcs)              | [`forrest.go`](./frames/forrest.go)           | [`run-forrest-run`](https://github.com/hexrcs/run-forrest-run)  |
| [jmhobbs](https://github.com/jmhobbs)            | [`parrot.go`](./frames/parrot.go)             | [`terminal-parrot`](https://github.com/jmhobbs/terminal-parrot) |
| [ahs3n](https://github.com/ahs3n)                | [`knot.go`](./frames/knot.go)                 | [`torus-knot`](https://github.com/ahs3n/torus-knot/)            |

## Related Projects

* [ascii-live](https://github.com/hugomd/ascii-live) (upstream)
* [parrot.live](https://github.com/hugomd/parrot.live)
* [terminal-parrot](https://github.com/jmhobbs/terminal-parrot)
* [cultofthepartyparrot.com](https://github.com/jmhobbs/cultofthepartyparrot.com)
* [parrotsay](https://github.com/matheuss/parrotsay)

## License

GPL-3.0, inherited from upstream. See [LICENSE](./LICENSE).
