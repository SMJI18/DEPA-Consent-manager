.PHONY: api frontend test lint build db-setup db-upgrade db-demo provider demo browser-test

api:
	cd Backend && go run .

frontend:
	npm --prefix frontend run dev

test:
	cd Backend && go test ./...
	npm --prefix frontend test

lint:
	cd Backend && go vet ./...
	npm --prefix frontend run lint

build:
	mkdir -p Backend/bin
	cd Backend && go build -o bin/depa .
	npm --prefix frontend run build

db-setup:
	test -n "$$DATABASE_URL"
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/schema.sql
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/migrations/002_production_hardening.sql
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/migrations/003_account_security.sql

db-upgrade:
	test -n "$$DATABASE_URL"
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/upgrade-consent-workflow.sql
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/migrations/002_production_hardening.sql
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/migrations/003_account_security.sql

db-demo:
	test "$$APP_ENV" = development
	test -n "$$DATABASE_URL"
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/demo.sql

provider:
	mkdir -p Backend/bin
	cd Backend && go build -o bin/education-provider ./cmd/education-provider

demo: provider
	DEMO_PROVIDER_BINARY="$(CURDIR)/Backend/bin/education-provider" node scripts/demo.mjs

browser-test:
	npm --prefix frontend run test:e2e

.PHONY: smoke
smoke:
	sh scripts/smoke.sh
