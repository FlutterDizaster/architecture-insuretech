FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /scaletestapp .

FROM scratch
COPY --from=build /scaletestapp /scaletestapp
ENV GOMEMLIMIT=24MiB
EXPOSE 8080
ENTRYPOINT ["/scaletestapp"]
