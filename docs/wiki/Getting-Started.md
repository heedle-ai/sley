## 1. Install Go 1.23+

**macOS (Apple Silicon)**

```bash
brew install go
go version
```

**Linux (amd64 or arm64)**

```bash
GO_VERSION=1.24.7
ARCH=$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')
curl -fsSLO "https://go.dev/dl/go${GO_VERSION}.linux-${ARCH}.tar.gz"
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf "go${GO_VERSION}.linux-${ARCH}.tar.gz"
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile && source ~/.profile
go version
```

Distribution packages (`apt install golang`) are often too old. Check `go version` reports 1.23 or later.

## 2. Use sley in your module

heedle-ai's repos refer to each other by relative path. Clone sley beside your module, and in your module's directory:

```bash
go mod edit -require=github.com/heedle-ai/sley@v0.0.0 -replace=github.com/heedle-ai/sley=../sley
```

Then call it:

```go
func ExampleScore() {
	for _, pattern := range []string{"wd", "dig", "wdx"} {
		score, positions := sley.Score(pattern, "weekday-digest")
		fmt.Println(pattern, score, positions)
	}
	// Output:
	// wd 41 [0 8]
	// dig 80 [8 9 10]
	// wdx 0 []
}
```

This is in `doc_examples_test.go`, with `fmt` and `github.com/heedle-ai/sley` imported, so `go test` checks it.

## 3. Work on sley itself

```bash
mkdir -p ~/src/heedle-ai && cd ~/src/heedle-ai
git clone https://github.com/heedle-ai/sley.git
cd sley
go vet ./...
go test -race ./...
bash .github/invariants.sh
```

Run only the laws, only the bounds, or only the runnable examples:

```bash
go test -run TestLaw_ -v ./...
go test -run TestInv_ -v ./...
go test -run Example -v ./...
```

Fuzz one function against its reference and its brute-force version for a minute:

```bash
go test -run '^$' -fuzz FuzzDiff -fuzztime 60s
```

The fuzz targets are `FuzzDistance`, `FuzzDiff`, `FuzzAlign`, `FuzzScore` and `FuzzRank`. An input that fails is written to `testdata/fuzz/`; keep it there.

Next: [Distance](Distance).
