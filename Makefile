IPs := 1.1.1.1 217.60.195.1 171.25.193.79

run:
	@for ip in $(IPs); do \
		echo "== $$ip"; \
		go run . $$ip; \
	done
