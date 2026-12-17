package combos

// XmodContexts are the contexts of combos/<lang>/xmod/_meta.json: xmod, and for Go xwork.
func XmodContexts(lang string) []string {
	out := []string{"xmod"}
	if lang == "go" {
		out = append(out, "xwork")
	}
	return append(out, xmodPickedOwn[lang]...)
}

// XmodJoin is the join form of the two modules of combos/<lang>/xmod/_meta.json (SPEC §8): Go replace, Dart path-dep, Rust workspace.
func XmodJoin(lang string) string {
	return map[string]string{"go": "replace", "dart": "path-dep", "rust": "workspace"}[lang]
}
