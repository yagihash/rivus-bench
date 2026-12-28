module depapp

go 1.27

require (
	example.invalid/rbcalldep v1.0.0
	github.com/yagihash/rivus-bench v0.0.0
)

replace github.com/yagihash/rivus-bench => ../../../..
