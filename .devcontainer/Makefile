.PHONY: help
.DEFAULT_GOAL := help

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

start-background: ## docker compose start database-postgres
	docker compose start database-postgres

stop: ## docker compose stop
	docker compose stop

down: ## docker compose down --rmi all --volumes --remove-orphans
	docker compose down --rmi all --volumes --remove-orphans
