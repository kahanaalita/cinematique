test:
	go test ./...

test-integration:
	go test -tags=integration ./...

lint:
	golangci-lint run --timeout=5m

build:
	go test ./... -run '^$$'

k8s-validate:
	test -s k8s/deployments.yaml
	test -s k8s/services.yaml
	test -s k8s/statefulsets.yaml
	test -s k8s/hpa.yaml
	test -s k8s/network-policies.yaml
