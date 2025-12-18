FROM golang:alpine AS build

COPY . /rayserver

RUN <<EOF
cd /rayserver
go build
EOF

FROM scratch
COPY --from=build /rayserver/rayserver /server
CMD [ "/server" ]