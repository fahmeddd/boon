# Build stage: compile boon into one static binary
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /boon .

# Run stage: just the binary
FROM alpine:3.20
COPY --from=build /boon /boon
ENV PORT=8000 BOON_DB=/data/boon.db
VOLUME /data
EXPOSE 8000
CMD ["/boon"]
