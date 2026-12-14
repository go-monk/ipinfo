HOSTS := spotify.com oracle.com tor-exit-read-me.dfri.se

.PHONY: test
test:
	@for d in $(HOSTS); do \
		ip=$$(dig +short $$d | head -n 1); \
		echo "== $$d ($$ip)"; \
		if [ -z "$$ip" ]; then echo "can't resolve $$d"; continue; fi; \
		go run . $$ip; \
	done
