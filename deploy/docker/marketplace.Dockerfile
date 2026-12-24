# check=skip=InvalidDefaultArgInFrom
#
# Image of the marketplace (docs/architecture/README.md §11, ADR 0021). Built
# from web/ with `task web:image`, which passes the argument:
#
#   NODE_VERSION  the version in web/.nvmrc, the only place that pins it; so it
#                 has no default here, and the check above is skipped
#
# The image holds no configuration: every variable of
# web/marketplace/.env.example is read when the container starts.
# web/.dockerignore keeps local .env files and tests out of the build.
ARG NODE_VERSION

FROM node:${NODE_VERSION}-slim AS build
ENV NEXT_TELEMETRY_DISABLED=1
WORKDIR /src
# The manifests of the workspace, without the code: the dependencies are
# installed in a layer of their own, which a change to the code does not
# invalidate. A new package of the workspace needs a line here.
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY marketplace/package.json marketplace/
COPY packages/api-client/package.json packages/api-client/
COPY packages/ui/package.json packages/ui/
# packageManager is "pnpm@<version>", which is also what npm installs.
RUN npm install --global "$(node -p 'require("./package.json").packageManager')"
# The app and the workspace packages it depends on, without the tools of the
# workspace root.
RUN pnpm install --frozen-lockfile --filter "marketplace..."
COPY marketplace/ marketplace/
COPY packages/ packages/
RUN pnpm --filter marketplace build
# The standalone output leaves the static files to a CDN; here the server
# serves them itself.
RUN cp -r marketplace/.next/static marketplace/.next/standalone/marketplace/.next/static

FROM node:${NODE_VERSION}-slim AS runtime
# The server listens on HOSTNAME, which Docker otherwise sets to the container
# id.
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=3000
WORKDIR /app
# Owned by root, so the server cannot change its own code.
COPY --from=build /src/marketplace/.next/standalone/ ./
# The node user of the image. A number, because Kubernetes cannot check
# runAsNonRoot against a name.
USER 1000:1000
EXPOSE 3000
ENTRYPOINT ["node", "marketplace/server.js"]
