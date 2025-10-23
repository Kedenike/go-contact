#!/bin/bash

CONTAINER_NAME_PREFIX="go-contact-backend"

TASK_ID=$(docker ps -a --format "{{.ID}} {{.Names}}" | grep $CONTAINER_NAME_PREFIX | cut -d ' ' -f1) &&
  docker stop $TASK_ID || true &&
  REPO_ID=$(docker images -a --format "{{.ID}} {{.Repository}}" | grep $CONTAINER_NAME_PREFIX | cut -d ' ' -f1) &&
  docker rmi -f $REPO_ID || true &&
  docker compose up --build --force-recreate
