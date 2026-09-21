.PHONY: test race vet validate

test:
	./scripts/validate.sh test

race:
	./scripts/validate.sh race

vet:
	./scripts/validate.sh vet

validate:
	./scripts/validate.sh all
