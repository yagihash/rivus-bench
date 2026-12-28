package truth

// The data that the Rust resolver reads by name (the input hash includes only the entries whose name the fixture source calls, see inputs.go).

// rustStdEntries is the std function that the source calls where std runs a fixture function (kind `std-callback`), by the name written
// at the site, which is the call that runs the function, not an adapter that only builds a lazy iterator (`map`, `filter` and
// `take_while` on an iterator run nothing; the call that drives them does): a consumer of Iterator, or a method of a slice or an
// Option that takes the closure itself. The name is as std documents it (`Iterator::fold`, not the path of the type that implements it)
// and is taken from the source, never from the frames of std (§2.3). A name that exists on more than one type (`map` on Option, Result and
// Iterator; `retain` on Vec and HashMap; `unwrap_or_else` on Option and Result) is listed once, for the type the templates use (`Option::map`): the text at the site
// does not tell the type, so a template that calls the other one gets the wrong entry, and has to use the listed type.
var rustStdEntries = map[string]string{
	"collect": "Iterator::collect", "count": "Iterator::count", "fold": "Iterator::fold", "for_each": "Iterator::for_each", "sum": "Iterator::sum",
	"sort_by": "slice::sort_by", "max_by_key": "Iterator::max_by_key", "catch_unwind": "std::panic::catch_unwind", "map": "Option::map", "unwrap_or_else": "Option::unwrap_or_else",
	"find": "Iterator::find", "any": "Iterator::any", "position": "Iterator::position", "retain": "Vec::retain", "and_modify": "Entry::and_modify",
	"with": "LocalKey::with", "get_or_insert_with": "Option::get_or_insert_with", "force": "LazyCell::force",
}
