module depfieldapp

go 1.27

require (
	example.invalid/rbstoredep v1.0.0
	github.com/yagihash/rivus-bench v0.0.0
)

replace github.com/yagihash/rivus-bench => ../../../..
