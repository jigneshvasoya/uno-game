# Traefik from its official image, on a base without a shell or busybox, whose
# flaw is SEC-017. Traefik is one program and needs nothing else.
FROM traefik:v3 AS traefik

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=traefik /usr/local/bin/traefik /usr/local/bin/traefik
# Compose runs it as the owner of the certificate, who cannot read the default
# directory, where Traefik looks for a settings file.
WORKDIR /
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/traefik"]
