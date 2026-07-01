NAMES = errors metrics pprof tracing logging apperror email sfqb queryify postgresql redis nats core minio dragonfly
## wsmanager
## in the feature kafka rabbitmq clickhouse price
## errors pprof wsmanager tracing email sfqb queryify

SHELL := /bin/bash

.PHONY: tags
tags:
	@for name in $(NAMES); do \
		version=$$(cat $(CURDIR)/$$name/version) && echo "work with $$name and $$version" && \
		tag=$$name/v$$version && echo "tag: $$tag" && \
		if [[ ! $$(git tag -l "$$tag") ]]; then \
			git tag -a "$$tag" -m "" && \
			git push origin "$$tag" -o ci.skip; \
		fi; \
	done

.PHONY: init

init:
	@for name in $(NAMES); do \
		echo $$name && \
		cd $$name && \
		go mod init github.com/jwm1rr0rb10/libraries/backend/golang/$$name || true && \
		go mod tidy || true && \
		go get -u ./... && \
		cd ..; \
	done
