# Dev image for `task dev`: Hugo, Node.js (runs the Tailwind CLI) and bun.
FROM oven/bun:1.4.5-alpine@sha256:da816670775f4c2b4e990b6b1847cf5540dcdc721a42033dd331ce7a88ba6a3b AS bun

FROM ghcr.io/gohugoio/hugo:v0.172.3@sha256:9a16babd604d23ada7858b9171a4d7d9c5c74c468c71548ba84ef6f4a8b7c050
COPY --from=bun /usr/local/bin/bun /usr/local/bin/bun
COPY --chmod=755 scripts/dev.sh /usr/local/bin/dev.sh
# Named volumes take the ownership of these directories on first use.
USER root
RUN install -d -o hugo -g hugo /cache/hugo /project/node_modules
USER hugo
EXPOSE 1313
ENTRYPOINT ["/usr/local/bin/dev.sh"]
