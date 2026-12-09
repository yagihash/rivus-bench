package combos

// XmodContexts are the contexts of combos/<lang>/xmod/_meta.json: xmod, and for Go xwork.
func XmodContexts(lang string) []string {
	if lang == "go" {
		return []string{"xmod", "xwork"}
	}
	return []string{"xmod"}
}

// XmodJoin is the join form of the two modules of combos/<lang>/xmod/_meta.json (SPEC §8): Go replace, Dart path-dep, Rust workspace.
func XmodJoin(lang string) string {
	return map[string]string{"go": "replace", "dart": "path-dep", "rust": "workspace"}[lang]
}
