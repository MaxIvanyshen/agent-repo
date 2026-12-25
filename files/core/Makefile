.PHONY: hooks check repo-rules lint test

check: hooks repo-rules lint test

hooks:
	@git config core.hooksPath .githooks

repo-rules:
	@python3 tools/check-repo.py
	@python3 tools/check-comments.py

lint:
	<<FILL: format check and linter, with a complexity limit>>

test:
	<<FILL: test command>>
