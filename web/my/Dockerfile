# syntax=docker/dockerfile:1
# my-app: the account, signed in at the issuer as the "my" client. Context: the repository root, since the app
# imports ../../i18n.
#   docker build -f web/my/Dockerfile --build-arg ORIGIN=https://my.example.com -t my-app .

FROM oven/bun:1.4.2-alpine AS build
# The app's own address, built in: adapter-node does not read it at run time.
ARG ORIGIN
WORKDIR /src/web/my
COPY web/my/package.json web/my/bun.lock web/my/bunfig.toml ./
RUN --mount=type=cache,target=/root/.bun/install/cache bun install --frozen-lockfile --ignore-scripts
COPY i18n /src/i18n
COPY web/my /src/web/my
RUN ORIGIN="${ORIGIN}" bun run build \
	&& rm -rf node_modules \
	&& bun install --frozen-lockfile --production --ignore-scripts

FROM node:24-alpine
ARG VERSION=dev
LABEL org.opencontainers.image.title="my-app" \
	org.opencontainers.image.version="${VERSION}" \
	org.opencontainers.image.source="https://github.com/a1i6ek/id"
WORKDIR /app
ENV NODE_ENV=production PORT=3002
# Owned by root, run as node: the server cannot change its own code.
COPY --from=build --chown=root:root /src/web/my/package.json ./
COPY --from=build --chown=root:root /src/web/my/node_modules ./node_modules
COPY --from=build --chown=root:root /src/web/my/build ./build
USER node
EXPOSE 3002
CMD ["node", "build"]
