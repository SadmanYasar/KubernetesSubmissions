FROM rust:alpine AS builder

RUN apk add --no-cache musl-dev pkgconfig openssl-dev

WORKDIR /usr/src/broadcaster
COPY Cargo.toml Cargo.lock* ./

COPY src ./src
RUN cargo build --release

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /usr/src/broadcaster/target/release/broadcaster /app/broadcaster

CMD ["/app/broadcaster"]
