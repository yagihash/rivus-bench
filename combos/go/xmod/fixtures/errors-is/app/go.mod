module xmodapp

go 1.27

require (
	github.com/yagihash/rivus-bench v0.0.0
	xmodlib v0.0.0
)

replace (
	github.com/yagihash/rivus-bench => ../../../../../..
	xmodlib => ../lib
)
