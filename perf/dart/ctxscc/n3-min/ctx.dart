import 'bench.dart';
import 'u0000.dart';

class Ctx {
  Set<int> a0 = <int>{};
  Set<int> a1 = <int>{};
  Set<int> w = <int>{};
  Set<int> spare = <int>{};
}

void each(int times, void Function(int) body) {
  for (var i = 0; i < times; i++) {
    body(i);
  }
}

int sum(Set<int> s) {
  var t = 0;
  for (final v in s) {
    t += v;
  }
  return t;
}

void drive() {
  final c = Ctx();
  c.a0.add(source(0));
  c.a1.add(source(1));
  c.w.add(source(2));
  c.w = <int>{1};
  for (var r = 0; r < 2; r++) {
    f0(c, 3);
  }
  sink(0, sum(c.a0));
  sink(1, sum(c.a1));
  sink(2, sum(c.w));
  sink(3, sum(c.spare));
}

class S_Ctx {
  Set<String> a0 = <String>{};
  Set<String> a1 = <String>{};
  Set<String> w = <String>{};
  Set<String> spare = <String>{};
}

void s_each(int times, void Function(int) body) {
  for (var i = 0; i < times; i++) {
    body(i);
  }
}

String s_join(Set<String> s) {
  return (s.toList()..sort()).join();
}

void s_drive() {
  final c = S_Ctx();
  c.a0.add(sourceString(0));
  c.a1.add(sourceString(1));
  c.w.add(sourceString(2));
  c.w = <String>{'a'};
  for (var r = 0; r < 2; r++) {
    s_f0(c, 3);
  }
  sinkString(0, s_join(c.a0));
  sinkString(1, s_join(c.a1));
  sinkString(2, s_join(c.w));
  sinkString(3, s_join(c.spare));
}
