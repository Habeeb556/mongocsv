#!/bin/sh
#
# Build the mongocsv RPM.
#
#   packaging/build-rpm.sh                          # build the binary here, then the RPM
#   MONGOCSV_BIN=dist/mongocsv packaging/build-rpm.sh   # package an existing binary
#   RPMBUILD=/tmp/rpm packaging/build-rpm.sh            # somewhere else
#
# Needs: tar, gzip, rpm-build — and Go only when MONGOCSV_BIN is not given.
# On a RHEL/Rocky/Alma host: sudo dnf install -y rpm-build tar gzip
set -eu

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(dirname "$here")
cd "$root"

# The spec is the source of truth for the version; the binary reports the same
# number so `mongocsv --version` and `rpm -q mongocsv` agree.
version=$(sed -n 's/^Version:[[:space:]]*//p' packaging/mongocsv.spec | head -n 1)
[ -n "$version" ] || { echo "cannot read Version: from packaging/mongocsv.spec" >&2; exit 1; }

name=mongocsv
top=${RPMBUILD:-$PWD/rpmbuild}

mkdir -p "$top/SOURCES" "$top/SPECS" "$top/BUILD" "$top/BUILDROOT" "$top/RPMS" "$top/SRPMS"

binary=${MONGOCSV_BIN:-}
if [ -z "$binary" ]; then
    command -v go >/dev/null 2>&1 || {
        echo "go is not installed; set MONGOCSV_BIN to a linux/amd64 binary" >&2
        exit 1
    }
    echo "building the binary"
    CGO_ENABLED=0 go build -trimpath \
        -ldflags "-s -w -X main.version=$version" \
        -o "$top/mongocsv" ./cmd/mongocsv
    binary=$top/mongocsv
fi
[ -f "$binary" ] || { echo "no binary at $binary" >&2; exit 1; }

# Only what the spec installs: the sources of the Go program are not needed in
# the package, the binary is Source1.
tar czf "$top/SOURCES/$name-$version.tar.gz" \
    --transform "s,^\.,$name-$version," \
    ./packaging ./LICENSE ./README.md
cp "$binary" "$top/SOURCES/$name-bin"
chmod 0755 "$top/SOURCES/$name-bin"

cp packaging/mongocsv.spec "$top/SPECS/$name.spec"
rpmbuild -bb "$top/SPECS/$name.spec" \
    --define "_topdir $top" \
    --define "_sourcedir $top/SOURCES"

echo
echo "built:"
find "$top/RPMS" -name "$name-*.rpm" -print
