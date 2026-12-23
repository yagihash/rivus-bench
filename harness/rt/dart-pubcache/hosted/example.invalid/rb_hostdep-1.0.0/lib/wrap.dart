/// The wrapping members of the `hostdep` axis: each puts the function it is given in a closure of its own before another function
/// calls it, once ([wrapped]) or twice ([wrappedTwice]). Ordinary source with no probes, like rb_hostdep.dart.
library;

T wrapped<T>(T Function() f) => _call(() => f());

T wrappedTwice<T>(T Function() f) => _outer(() => f());

T _outer<T>(T Function() g) => _call(() => g());

T _call<T>(T Function() g) => g();
