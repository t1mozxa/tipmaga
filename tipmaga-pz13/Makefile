.PHONY: run bench load cpu heap

run:
	go run ./cmd/api

bench:
	go test -bench=. -benchmem ./internal/work

load:
	hey -z 60s -c 8 http://localhost:8080/work

cpu:
	curl -s -o profiles/cpu.pprof "http://localhost:8080/debug/pprof/profile?seconds=30"

heap:
	curl -s -o profiles/heap.pprof "http://localhost:8080/debug/pprof/heap"