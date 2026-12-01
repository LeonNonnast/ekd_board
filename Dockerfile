FROM node:24.22.3-alpine3.23 AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run typecheck && npm run build

FROM golang:1.27.4-alpine3.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY kpi/ kpi/
COPY contracts/kpi/ contracts/kpi/
COPY --from=web /src/internal/webembed/dist/ internal/webembed/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.23.3 AS runtime
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S -G app -u 10001 app
COPY --from=build /server /server
COPY docs/licenses/ /usr/share/licenses/energy-dashboard/
USER 10001:10001
ENV APP_ENV=production PORT=8080
EXPOSE 8080
ENTRYPOINT ["/server"]
