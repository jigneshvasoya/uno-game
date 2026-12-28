# Traefik from its official image, on a base without a shell or busybox, whose
# flaw is SEC-017. Traefik is one program and needs nothing else.
FROM traefik:v3@sha256:1b619d8d1a5b81c0669c88bb131d09e8fbf578f5105e6d4bc516121ef7db0a09 AS traefik

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=traefik /usr/local/bin/traefik /usr/local/bin/traefik
# Compose runs it as the owner of the certificate, who cannot read the default
# directory, where Traefik looks for a settings file.
WORKDIR /
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/traefik"]
