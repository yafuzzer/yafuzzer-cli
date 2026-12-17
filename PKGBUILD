pkgname=yafuzzer-cli
pkgver=0.1.0
pkgrel=1
pkgdesc='Read-only command line client for Yafuzzer'
arch=('x86_64' 'aarch64')
url='https://github.com/yafuzzer/yafuzzer-cli'
makedepends=('go')
optdepends=('openssh: remote contexts')
options=('!debug' '!strip')
source=()
sha256sums=()

build() {
  cd "$startdir"
  local meta=github.com/yafuzzer/yafuzzer-cli/internal/version
  CGO_ENABLED=0 go build -mod=readonly -buildvcs=false -trimpath \
    -ldflags "-X $meta.Version=$pkgver" -o "$srcdir/yaf" ./cmd/yaf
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
