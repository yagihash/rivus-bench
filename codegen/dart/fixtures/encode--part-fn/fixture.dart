import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// encode--part-fn: for each unit a flow function and its control, which differs from it in one line.

class CellInt {
  final int alpha;
  final int beta;

  CellInt({required this.alpha, required this.beta});
}

void flow_int_alpha() {
  p('fixture.dart:14:6 flow_int_alpha');
  final c = CellInt(alpha: source(), beta: 20);
  final m = _$CellIntToJson(c);
  final out = m['alpha'] as int;
  sink(out);
}

void ctrl_int_alpha() {
  p('fixture.dart:22:6 ctrl_int_alpha');
  final c = CellInt(alpha: source(), beta: 20);
  final m = _$CellIntToJson(c);
  final out = m['beta'] as int;
  sink(out);
}

void flow_int_beta() {
  p('fixture.dart:30:6 flow_int_beta');
  final c = CellInt(beta: source(), alpha: 20);
  final m = _$CellIntToJson(c);
  final out = m['beta'] as int;
  sink(out);
}

void ctrl_int_beta() {
  p('fixture.dart:38:6 ctrl_int_beta');
  final c = CellInt(beta: source(), alpha: 20);
  final m = _$CellIntToJson(c);
  final out = m['alpha'] as int;
  sink(out);
}

class CellString {
  final String alpha;
  final String beta;

  CellString({required this.alpha, required this.beta});
}

void flow_string_alpha() {
  p('fixture.dart:53:6 flow_string_alpha');
  final c = CellString(alpha: sourceString(), beta: 'c20');
  final m = _$CellStringToJson(c);
  final out = m['alpha'] as String;
  sinkString(out);
}

void ctrl_string_alpha() {
  p('fixture.dart:61:6 ctrl_string_alpha');
  final c = CellString(alpha: sourceString(), beta: 'c20');
  final m = _$CellStringToJson(c);
  final out = m['beta'] as String;
  sinkString(out);
}

void flow_string_beta() {
  p('fixture.dart:69:6 flow_string_beta');
  final c = CellString(beta: sourceString(), alpha: 'c20');
  final m = _$CellStringToJson(c);
  final out = m['beta'] as String;
  sinkString(out);
}

void ctrl_string_beta() {
  p('fixture.dart:77:6 ctrl_string_beta');
  final c = CellString(beta: sourceString(), alpha: 'c20');
  final m = _$CellStringToJson(c);
  final out = m['alpha'] as String;
  sinkString(out);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int_alpha': flow_int_alpha, 'ctrl_int_alpha': ctrl_int_alpha, 'flow_int_beta': flow_int_beta, 'ctrl_int_beta': ctrl_int_beta, 'flow_string_alpha': flow_string_alpha, 'ctrl_string_alpha': ctrl_string_alpha, 'flow_string_beta': flow_string_beta, 'ctrl_string_beta': ctrl_string_beta};
