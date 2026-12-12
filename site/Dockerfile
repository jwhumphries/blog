FROM ghcr.io/jwhumphries/tailwindcss:latest@sha256:eafab9f40976c19ccc7922b0d806c2ecbb5d73d2755e9f32c7e32d2d0aed0bc0 AS tailwind
FROM ghcr.io/gohugoio/hugo:latest@sha256:4cc9f383086c0fba180efcf7132cf2f025969c462fedf5fcd2bf921915416797 AS hugo

COPY --from=tailwind /usr/local/bin/tailwindcss /usr/local/bin/

FROM hugo AS dev
EXPOSE 1313
COPY --chmod=755 scripts/dev.sh /entrypoint.sh
ENTRYPOINT ["/entrypoint.sh"]
