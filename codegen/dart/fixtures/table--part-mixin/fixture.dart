import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// table--part-mixin: for each unit a flow function and its control, which differs from it in one line.

enum FieldInt with _$FieldIntMixin {
  vi,
  wi,
}

void flow_int() {
  p('fixture.dart:12:6 flow_int');
  final a = source();
  final b = 20;
  final m = <String, int>{};
  m[FieldInt.vi.label] = a;
  m[FieldInt.wi.label] = b;
  sink(m['vi']!);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final a = source();
  final b = 20;
  final m = <String, int>{};
  m[FieldInt.vi.label] = a;
  m[FieldInt.wi.label] = b;
  sink(m['wi']!);
}

enum FieldString with _$FieldStringMixin {
  vs,
  ws,
}

void flow_string() {
  p('fixture.dart:37:6 flow_string');
  final a = sourceString();
  final b = 'c20';
  final m = <String, String>{};
  m[FieldString.vs.label] = a;
  m[FieldString.ws.label] = b;
  sinkString(m['vs']!);
}

void ctrl_string() {
  p('fixture.dart:47:6 ctrl_string');
  final a = sourceString();
  final b = 'c20';
  final m = <String, String>{};
  m[FieldString.vs.label] = a;
  m[FieldString.ws.label] = b;
  sinkString(m['ws']!);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
