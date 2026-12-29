go_flags := "-buildvcs=false"
dist := justfile_directory() / "dist"

build:
    mkdir -p dist
    CGO_ENABLED=0 go build {{go_flags}} -trimpath -ldflags='-s -w' -o dist/perpane .

run:
    go run {{go_flags}} .

test:
    go test {{go_flags}} ./...
    go vet {{go_flags}} ./...

rpm: build
    cp LICENSE packaging/perpane.desktop packaging/perpane.svg dist/
    rpmbuild -bb --define "_tmppath {{dist}}" --define "_topdir {{dist}}/rpmbuild" \
        --define "_sourcedir {{dist}}" --define "_rpmdir {{dist}}" \
        packaging/perpane.spec

# Regenerate the README screenshots and docs/perpane-intro.mp4 (needs ffmpeg).
media:
    go test {{go_flags}} -tags media -run TestMedia -count=1 .
