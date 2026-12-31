# Mini Jetpack

Mini Jetpack is a Go game built with Ebitengine. Run these commands from the
repository root with the Go version in `go.mod` or newer.

- Play on a desktop with a graphical display using `go run .`.
- Run all tests with `go test ./...`. On headless Linux, use
  `xvfb-run -a go test ./...` as in CI.
- Build with `./run_build_web.sh` in a POSIX shell using a full Go distribution
  that includes `wasm_exec.js`. Serve `build_web/` over HTTP and open
  `main.html` to try the game.

## Where to work

- Root `*.go` files handle startup (`main.go`), game state (`game.go`),
  updates (`gameupdate.go`), drawing (`gamedraw.go`) and level loading (`level.go`).
- `scenes/` handles planet travel, `hud/` draws the status display and
  `objects/` contains the player, enemies, rocket and platforms.
- `main.go` embeds `assets/` in both the native binary and the WebAssembly
  build. Put new resources there, register them in the appropriate loader
  (e.g. `sprite.go` or `sound.go`) and rebuild to pick up changes.
- `graphify-out/` is generated. Do not edit it by hand.

## Contributing

Follow [CONTRIBUTING.md](CONTRIBUTING.md). Write in English. When possible,
write a failing test, implement the change, then refactor. Run the full test
suite before opening a PR. Use the present-tense infinitive in commit messages
(e.g. `Add level loader`). Reference the issue number and use a closing
keyword in the final commit (e.g. `Add an agent guide, closes #41`).
