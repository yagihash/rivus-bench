package main

// The take replaces this file by its driver. These stand-ins keep the committed program compiling by itself.

func source(id string) int          { return 0 }
func sourceString(id string) string { return "" }
func sink(id string, v int)         {}
func sinkString(id, v string)       {}
func d() bool                       { return false }

func main() {}
