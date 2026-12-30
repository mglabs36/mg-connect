#!/usr/bin/env bash
# Depodaki koddan RPM üretir: bash linux/packaging/rpm.sh  (sonuç: build/rpm)
set -euo pipefail
cd "$(dirname "$0")/../.."
V=$(sed -n 's/^Version: *//p' linux/packaging/mg-connect.spec); O="$PWD/build/rpm"; mkdir -p "$O/SOURCES"
tar --exclude=./build --exclude=./.git --exclude=./ios --exclude=./android --transform "s,^\.,mg-connect-$V," -czf "$O/SOURCES/mg-connect-$V.tar.gz" .
rpmbuild -ba --define "_topdir $O" linux/packaging/mg-connect.spec
find "$O" -name '*.rpm'
