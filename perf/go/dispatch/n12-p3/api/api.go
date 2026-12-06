package api

type Op interface{ Apply(x int) int }

type SOp interface{ Apply(x string) string }
