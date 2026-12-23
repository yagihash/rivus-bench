/// The hosted dependency of the `hostdep` and `throwdep` axes of axes/dart. For `hostdep`, each member calls the function it is given and
/// hands back its result. For `throwdep`, [refuse] and [fetchLater] throw a [DepError] that carries their argument.
/// It is ordinary source with no probes: a call inside it is not a row of the truth (docs/SPEC.md §2). The runtime knows its frames by
/// the package name (harness/rt/dart/lib/rt.dart).
library;

T run<T>(T Function() f) => f();

T startSpan<T>(T Function(int span) f) => f(7);

Future<T> later<T>(Future<T> Function() f) async {
  await null;
  return await f();
}

T relay<T>(T Function() f) => _inner(f);

T _inner<T>(T Function() f) => f();

abstract interface class Runner {
  T go<T>(T Function() f);
}

Runner runner() => _Direct();

class _Direct implements Runner {
  @override
  T go<T>(T Function() f) => f();
}

class Keeper<T> {
  Keeper(this.f);
  final T Function() f;
  T fire() => f();
}

class DepError implements Exception {
  DepError(this.value);
  final Object? value;
}

void refuse(Object? v) => throw DepError(v);

Future<int> fetchLater(Object? v) async {
  await null;
  throw DepError(v);
}
