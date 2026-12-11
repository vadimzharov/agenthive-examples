FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/guestbook .

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/guestbook /guestbook
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/guestbook"]
