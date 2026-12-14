DOMAINS := empatica.com ist.ac.at euba.sk

.PHONY: test
test:
	@for d in $(DOMAINS); do \
		ip=$$(dig +short $$d | head -n 1); \
		echo "== $$d ($$ip)"; \
		if [ -z "$$ip" ]; then echo "can't resolve $$d"; continue; fi; \
		go run . $$ip; \
	done
