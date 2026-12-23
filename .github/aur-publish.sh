#!/usr/bin/env bash
# Sets the AUR packages to a published release: aur-publish.sh VERSION
# With DRY_RUN=1 it reads the packages over HTTPS and prints the diff.
set -euo pipefail

version=${1:?usage: aur-publish.sh VERSION}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || {
    echo "not a version: $version" >&2; exit 1
}

base=ssh://aur@aur.archlinux.org
[[ -z ${DRY_RUN:-} ]] || base=https://aur.archlinux.org

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
gh release download "v$version" --pattern checksums.txt --dir "$work"

# sum FILE prints the checksum of a release asset.
sum() {
    awk -v f="$1" '$2 == f { print $1; n++ } END { exit n != 1 }' "$work/checksums.txt"
}

# publish PACKAGE [SUFFIX=ASSET]... sets sha256sums<SUFFIX> to the sum of ASSET.
publish() {
    local package=$1 dir=$work/$1 old pair suffix new
    shift
    git clone --quiet "$base/$package.git" "$dir"
    old=$(sed -n 's/^pkgver=//p' "$dir/PKGBUILD")
    if [[ $old == "$version" ]]; then
        echo "$package is already at $version"
        return
    fi
    # The oldest of the two must be the one on the AUR: never go back.
    [[ $(printf '%s\n' "$old" "$version" | sort -V | head -n 1) == "$old" ]] ||
        {
            echo "$package is at $old, newer than $version" >&2; return 1
        }

    sed -i.bak "s/^pkgver=.*/pkgver=$version/; s/^pkgrel=.*/pkgrel=1/" "$dir/PKGBUILD"
    sed -i.bak "s/pkgrel = .*/pkgrel = 1/; s/${old//./\\.}/$version/g" "$dir/.SRCINFO"
    for pair in "$@"; do
        suffix=${pair%%=*}
        new=$(sum "${pair#*=}")
        sed -i.bak "s/^sha256sums$suffix=.*/sha256sums$suffix=('$new')/" "$dir/PKGBUILD"
        sed -i.bak "s/sha256sums$suffix = .*/sha256sums$suffix = $new/" "$dir/.SRCINFO"
        grep -q "$new" "$dir/PKGBUILD" && grep -q "$new" "$dir/.SRCINFO"
    done
    rm -f "$dir"/*.bak "$dir"/.*.bak

    git -C "$dir" diff
    [[ -z ${DRY_RUN:-} ]] || return 0
    git -C "$dir" -c user.name="Parham Alvani" -c user.email="parham.alvani@gmail.com" \
        commit --quiet --all --message "Update to v$version"
    git -C "$dir" push --quiet origin HEAD:master
    echo "$package is now at $version"
}

publish darkubectl "=darkubectl-$version.tar.gz"
publish darkubectl-bin \
    "_x86_64=darkubectl_${version}_linux_amd64.tar.gz" \
    "_aarch64=darkubectl_${version}_linux_arm64.tar.gz"
