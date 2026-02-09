#!/bin/sh

GOOS=linux
GOARCH=arm
GOARM=7 
go build -o isystem-mqtt-pi
