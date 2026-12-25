.PHONY: hooks check repo-rules lint test

check: hooks repo-rules lint test ## the gate: pre-commit and CI run this

hooks:
	@git config core.hooksPath .githooks

repo-rules: ## docs, workflows and gate names match the repo
	@python3 tools/check-repo.py

# Pin tool versions here and nowhere else.
lint:
	<<FILL: format check and linter, with a complexity limit>>

test:
	<<FILL: test command>>
