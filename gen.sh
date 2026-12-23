#!/bin/bash

unset ALL LUT FW NOFMT NOEMBED

for arg in "$@"; do
    case "${arg,,}" in
        all) ALL=1 ;;
        lut) LUT=1 ;;
        fw)  FW=1 ;;
        nofmt)  NOFMT=1 ;;
        noembed) NOEMBED=1 ;;
    esac
done

export ALL LUT FW NOFMT NOEMBED

go generate ./gen
