ARG GO_VERSION
ARG NODE_VERSION
ARG PNPM_VERSION

FROM golang:${GO_VERSION} AS go-base

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY internal ./internal
COPY apps/sklcreds/*.go ./apps/sklcreds/
COPY apps/sklcreds/internal ./apps/sklcreds/internal

FROM go-base AS spec

RUN go run ./apps/sklcreds openapi > /openapi.json

FROM go-base AS go-build

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/sklcreds ./apps/sklcreds

FROM node:${NODE_VERSION} AS web

ARG PNPM_VERSION

ENV PNPM_HOME=/pnpm
ENV PATH=$PNPM_HOME/bin:$PNPM_HOME:$PATH

RUN curl -fsSL https://get.pnpm.io/install.sh | env PNPM_VERSION=${PNPM_VERSION} SHELL=bash bash -

WORKDIR /src

COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .pnpmfile.mjs ./
RUN pnpm fetch

COPY packages ./packages
COPY apps/sklcreds/js ./apps/sklcreds/js
RUN pnpm install --offline --frozen-lockfile --filter "{apps/sklcreds/js}..."

COPY --from=spec /openapi.json /src/apps/sklcreds/openapi.json

RUN pnpm --dir apps/sklcreds/js build

FROM gcr.io/distroless/static-debian13:nonroot

WORKDIR /app

COPY --from=go-build /out/sklcreds /app/sklcreds
COPY --from=web /src/apps/sklcreds/js/dist /app/static

ENV STATIC_DIR=/app/static

EXPOSE 8080

ENTRYPOINT ["/app/sklcreds"]
CMD ["serve"]
