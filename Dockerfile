# Static Go binary on distroless :nonroot (the Tulip image pattern). Warden
# only reads the cluster; it still gets no root and a read-only root fs.
# Both images are pinned by digest; Dependabot (monthly) moves them.
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/warden .

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/warden /warden
EXPOSE 8080
VOLUME ["/data"]
USER nonroot:nonroot
ENTRYPOINT ["/warden"]
CMD ["-db", "/data/warden.db"]
