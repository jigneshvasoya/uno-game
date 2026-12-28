# The official PostgreSQL image, with two fixes that it does not have yet
# (SEC-017). Remove a fix once the official image includes it.
FROM postgres:18-alpine

# 1. Install the fixed busybox.
# 2. Remove gosu, a tool built with an outdated Go library. The image needs it
#    only to switch from root to the postgres user, and this one starts as
#    postgres.
RUN apk upgrade --no-cache busybox busybox-binsh ssl_client \
    && rm /usr/local/bin/gosu

COPY backup.sh /usr/local/bin/backup

USER postgres
