#!/bin/bash

cd "$(dirname "$0")"

go build -o solution .

if [ $? -ne 0 ]; then
    echo "Build failed"
    exit 1
fi

./solution
