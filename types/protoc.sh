#!/bin/bash

for arg in "$@"; do
    if [[ $arg == path=* ]]; then
        PROTO_FILE="${arg#path=}"
    fi
done

PROTO_FILE="${PROTO_FILE:-pb/proto/click.proto}"

protoc \
  -I . \
  --go_out=. \
  --go-grpc_out=. \
  "$PROTO_FILE"