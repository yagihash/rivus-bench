// Hand-written program for prog_test.go: it plays the part of a program with its driver.
import 'package:rivus_bench_rt/prog.dart';

int twice(int x) {
  final $a = p('prog_fixture.dart:4:5 twice'); try {
  return x * 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void s1() {
  final a = source('a'), b = source('b');
  if (a > 0 && d()) {
    sink('k', 1);
  }
  sink('k2', twice(b));
  sinkString('s', sourceString('a'));
}

void s2() {}

Future<void> main(List<String> args) => runProgDriver(args, {'s1': s1, 's2': s2}, ['b', 'a'], files: args.contains('--no-files') ? [] : ['prog_fixture.dart']);
