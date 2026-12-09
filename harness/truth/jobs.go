package truth

import (
	"os"
	"runtime"
	"strconv"
)

// JobsEnv is the environment variable that sets the number of workers of a take (the flag -j overrides it).
const JobsEnv = "RIVUS_BENCH_JOBS"

// JobsFlag is the value of -j: when above 0 it is the number of workers of every take of this process.
var JobsFlag int

// Workers is the size of the pool of a take: -j (JobsFlag), else RIVUS_BENCH_JOBS (a positive integer), else runtime.NumCPU().
// Each worker starts toolchain processes (dart VMs, go builds, cargo), so a local machine can ask for fewer.
func Workers() int {
	if JobsFlag > 0 {
		return JobsFlag
	}
	if n, err := strconv.Atoi(os.Getenv(JobsEnv)); err == nil && n > 0 {
		return n
	}
	return runtime.NumCPU()
}
