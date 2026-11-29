.PHONY: api frontend test db-setup db-upgrade

api:
	cd Backend && go run .

frontend:
	cd frontend && npm run dev

test:
	cd Backend && go test ./...

db-setup:
	test -n "$$DATABASE_URL"
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/schema.sql

db-upgrade:
	test -n "$$DATABASE_URL"
	psql "$$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/upgrade-consent-workflow.sql
