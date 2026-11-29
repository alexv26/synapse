
.DEFAULT_GOAL := build

help:
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

build: ## Build the synapse binary
	go build -o synapse

exec: ## Build and execute synapse
	grep -rq synapse . && ./synapse || go build -o synapse && ./synapse

exec-no-pd: ## Build and execute synapse (no performance diagnostic)
	grep -rq synapse . && ./synapse -bypassPD || go build -o synapse && ./synapse -bypassPD

exec-no-pd-quicksum: ## Build and execute synapse (no performance diagnostic), quick summary
	grep -rq synapse . && ./synapse -bypassPD -hideDetails || go build -o synapse && ./synapse -bypassPD -hideDetails

exec-quicksum: ## Build and execute synapse, quick summary
	grep -rq synapse . && ./synapse -hideDetails || go build -o synapse && ./synapse -hideDetails 

clean:
	rm synapse