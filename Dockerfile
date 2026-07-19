FROM cgr.dev/chainguard/go AS build

WORKDIR /app
COPY . .

RUN go mod download
RUN make build


FROM gcr.io/distroless/cc-debian13

WORKDIR /app
COPY config.toml /app/
COPY --from=build /app/build/ /app

ENTRYPOINT ["./flowtime"]