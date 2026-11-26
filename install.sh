#!/bin/bash

docker build -t bot_stocks_docker_new . && \
docker run --name bot_stocks_docker_new_run -p 9099:9099 -d --restart=always --network host -v /etc/project:/etc/project -v /etc/ssl/certs/:/etc/ssl/certs/ -v /etc/timezone:/etc/timezone -v /etc/localtime:/etc/localtime bot_stocks_docker_new