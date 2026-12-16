#!/usr/bin/env bash
set -e
go build -o lost_shrine ./src
./lost_shrine
