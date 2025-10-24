
## Build
```sh
go build -o syncRTC .

CC=musl-gcc CGO_ENABLED=1 GOOS=linux go build -ldflags '-linkmode external -extldflags "-static -s -w"' -tags musl -trimpath=true .
ls -lh ./syncRTC
file ./syncRTC
sudo ./syncRTC
```
