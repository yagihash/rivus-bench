// Hand-written fixture for rt_test.go. It plays the part of a generated fixture.
import 'dart:async';
import '../rt.dart';

int add(int a) {
  p('fixture.dart:6:5 add');
  return a + 1;
}

Future<void> later() async {
  p('fixture.dart:11:3 later');
  await Future<void>.value();
  t(9);
}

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
    p('fixture.dart:23:11 cmp');
    return a - b;
  });
  if (d()) {
    throw StateError('boom');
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
