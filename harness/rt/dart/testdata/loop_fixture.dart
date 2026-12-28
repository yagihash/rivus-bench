// Hand-written fixture for loop_test.go: the first argument says how std or the fixture calls `work`.
import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

int work([int x = 0]) {
  final $a = p('loop_fixture.dart:5:5 work'); try {
  return x;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final int lazy = work();

Future<void> Function() body(String kind) => () async {
  switch (kind) {
    // std runs the callback from the event loop: no fixture frame below it
    case 'timer':
      Timer(Duration.zero, work);
      await Future<void>.delayed(const Duration(milliseconds: 1));
    case 'timer-after-run':
      Timer(Duration.zero, work);
    case 'when-complete':
      await Future<void>.value().whenComplete(work);
    case 'listen':
      await (Stream.value(1)..listen(work)).isEmpty.catchError((_) => true);
    // calls that have a site
    case 'direct':
      work();
    case 'std-callback':
      [1].forEach(work);
    case 'lazy-init':
      lazy;
    case 'await-std':
      await Stream.value(1).firstWhere((x) => work(x) == 1);
    case 'async':
      await Future<void>.value();
      work();
    case 'timer-closure': // the closure is not a function of the take; the call in it has its site
      Timer(Duration.zero, () => work());
      await Future<void>.delayed(const Duration(milliseconds: 1));
  }
};

Future<void> main(List<String> args) {
  final f = body(args.first);
  if (args.contains('--flows')) return runDriver(args, f, fixtureFile: 'loop_fixture.dart', flows: {'v': f});
  return runDriver(args, f, fixtureFile: 'loop_fixture.dart');
}
