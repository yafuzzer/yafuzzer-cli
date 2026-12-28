pkgname=yafuzzer-cli
pkgver=0.4.0
pkgrel=1
pkgdesc='Command line client for Yafuzzer'
arch=('x86_64' 'aarch64')
url='https://github.com/yafuzzer/yafuzzer-cli'
makedepends=('go')
optdepends=('openssh: remote contexts')
options=('!debug' '!strip')
source=()
sha256sums=()

# Do not attribute an extracted source archive to a parent checkout.
_yaf_commit() {
  local rev changes
  if [[ -e .git ]] && command -v git >/dev/null &&
     [[ $(git rev-parse --show-toplevel 2>/dev/null) == "$(pwd -P)" ]] &&
     rev=$(git rev-parse --verify 'HEAD^{commit}' 2>/dev/null) &&
     changes=$(git status --porcelain 2>/dev/null); then
    [[ -z $changes ]] || rev+=-dirty
    printf '%s' "$rev"
  else
    printf 'unknown'
  fi
}

build() {
  cd "$startdir"
  local meta=github.com/yafuzzer/yafuzzer-cli/internal/version
  local commit
  commit=$(_yaf_commit)
  CGO_ENABLED=0 go build -mod=readonly -buildvcs=false -trimpath \
    -ldflags "-X $meta.Version=$pkgver -X $meta.Commit=$commit" -o "$srcdir/yaf" ./cmd/yaf
  local shell
  for shell in bash zsh fish; do
    "$srcdir/yaf" completion "$shell" > "$srcdir/yaf.$shell"
  done
}

check() {
  cd "$startdir"
  go test -mod=readonly ./cmd/... ./internal/...
}

package() {
  install -Dm755 "$srcdir/yaf" "$pkgdir/usr/bin/yaf"
  install -Dm644 "$srcdir/yaf.bash" "$pkgdir/usr/share/bash-completion/completions/yaf"
  install -Dm644 "$srcdir/yaf.zsh" "$pkgdir/usr/share/zsh/site-functions/_yaf"
  install -Dm644 "$srcdir/yaf.fish" "$pkgdir/usr/share/fish/vendor_completions.d/yaf.fish"
}
