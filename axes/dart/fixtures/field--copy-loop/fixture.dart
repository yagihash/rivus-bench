import 'package:rivus_bench_rt/rt.dart';

// field--copy-loop: for each type a flow function and its control, which differs from it in one line.

class ItmInt {
  final int a;
  final int b;
  ItmInt(this.a, this.b);
}

List<ItmInt> dupInt(List<ItmInt> es) {
  p('fixture.dart:11:14 dupInt');
  final out = <ItmInt>[];
  for (final e in es) {
    out.add(e);
  }
  return out;
}

void flow_int() {
  p('fixture.dart:20:6 flow_int');
  final es = dupInt([ItmInt(source(), 20)]);
  sink(es[0].a);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final es = dupInt([ItmInt(source(), 20)]);
  sink(es[0].b);
}

class ItmString {
  final String a;
  final String b;
  ItmString(this.a, this.b);
}

List<ItmString> dupString(List<ItmString> es) {
  p('fixture.dart:38:17 dupString');
  final out = <ItmString>[];
  for (final e in es) {
    out.add(e);
  }
  return out;
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final es = dupString([ItmString(sourceString(), 'c20')]);
  sinkString(es[0].a);
}

void ctrl_string() {
  p('fixture.dart:53:6 ctrl_string');
  final es = dupString([ItmString(sourceString(), 'c20')]);
  sinkString(es[0].b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
