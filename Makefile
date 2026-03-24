.PHONY: test mutation fuzz fuzz-reverse fuzz-payment test-fake test-contract

# Path to the Pact FFI library
PACT_FFI_LIB_PATH = $(shell pwd)/lib

test:
	go test -v ./...

mutation:
	gremlins unleash ./mutation

fuzz:
	go test -v -fuzz=FuzzIsAdult -fuzztime=10s ./...

fuzz-reverse:
	go test -v -fuzz=FuzzReverse ./stringutils

fuzz-payment:
	go test -v -fuzz=FuzzProcessTransaction ./payment

test-fake:
	go test -v ./fakedata

# Running contract tests requires the native library to be in the linker path and runtime path.
test-contract:
	@export PACT_FFI_LIB_PATH=$(PACT_FFI_LIB_PATH) && \
	export CGO_LDFLAGS="-L$(PACT_FFI_LIB_PATH) -lpact_ffi" && \
	go test -v ./contract
