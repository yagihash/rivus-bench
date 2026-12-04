// Hand-written fixture for rt_test.go. It plays the part of a generated fixture.
import 'dart:async';
import '../rt.dart';

int add(int a) {
  final $a = p('fixture.dart:6:5 add'); try {
  return a + 1;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

Future<void> later() async {
  final $a = p('fixture.dart:11:3 later'); try {
  await Future<void>.value();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() => body();

void body() {
  t(1);
  if (d()) {
    t(2);
  } else {
    t(3);
  }
  add(1);
  final l = [3, 1, 2];
  l.sort((a, b) {
    final $a = p('fixture.dart:23:11 cmp'); try {
    return a - b;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } });
  if (d()) {
    boom();
  }
  t(4);
}

Future<void> main(List<String> args) {
  if (args.contains('--async')) {
    return runDriver(args, () async {
      await later();
      body();
    });
  }
  if (args.contains('--late')) {
    // Unawaited work that outlives its run: its records must be rejected, not leak.
    return runDriver(args, () {
      Timer.run(() => t(7));
      Timer.run(() => d());
      fixture();
    });
  }
  if (args.contains('--late-error')) {
    return runDriver(args, () {
      Timer.run(() => throw StateError('late'));
    });
  }
  return runDriver(args, fixture);
}

// A call that ends by throwing.
void boom() {
  final $a = p('fixture.dart:51:6 boom'); try {
  throw StateError('boom');
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
