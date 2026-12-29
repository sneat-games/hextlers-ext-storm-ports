set -eu
specscore spec lint --severity warning
specscore code deps --check
go mod tidy -diff
go mod verify
go vet ./...
go test -count=1 ./...
