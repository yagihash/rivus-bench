import 'package:rivus_bench_rt/rt.dart';

part 'fixture.g.dart';

// decode--part-fn: for each unit a flow function and its control, which differs from it in one line.

class CellInt {
  final int alpha;
  final int beta;

  CellInt({required this.alpha, required this.beta});
}

void flow_int_alpha() {
  p('fixture.dart:14:6 flow_int_alpha');
  final m = <String, dynamic>{'alpha': source(), 'beta': 20};
  final c = _$CellIntFromJson(m);
  sink(c.alpha);
}

void ctrl_int_alpha() {
  p('fixture.dart:21:6 ctrl_int_alpha');
  final m = <String, dynamic>{'alpha': source(), 'beta': 20};
  final c = _$CellIntFromJson(m);
  sink(c.beta);
}

void flow_int_beta() {
  p('fixture.dart:28:6 flow_int_beta');
  final m = <String, dynamic>{'beta': source(), 'alpha': 20};
  final c = _$CellIntFromJson(m);
  sink(c.beta);
}

void ctrl_int_beta() {
  p('fixture.dart:35:6 ctrl_int_beta');
  final m = <String, dynamic>{'beta': source(), 'alpha': 20};
  final c = _$CellIntFromJson(m);
  sink(c.alpha);
}

class CellString {
  final String alpha;
  final String beta;

  CellString({required this.alpha, required this.beta});
}

void flow_string_alpha() {
  p('fixture.dart:49:6 flow_string_alpha');
  final m = <String, dynamic>{'alpha': sourceString(), 'beta': 'c20'};
  final c = _$CellStringFromJson(m);
  sinkString(c.alpha);
}

void ctrl_string_alpha() {
  p('fixture.dart:56:6 ctrl_string_alpha');
  final m = <String, dynamic>{'alpha': sourceString(), 'beta': 'c20'};
  final c = _$CellStringFromJson(m);
  sinkString(c.beta);
}

void flow_string_beta() {
  p('fixture.dart:63:6 flow_string_beta');
  final m = <String, dynamic>{'beta': sourceString(), 'alpha': 'c20'};
  final c = _$CellStringFromJson(m);
  sinkString(c.beta);
}

void ctrl_string_beta() {
  p('fixture.dart:70:6 ctrl_string_beta');
  final m = <String, dynamic>{'beta': sourceString(), 'alpha': 'c20'};
  final c = _$CellStringFromJson(m);
  sinkString(c.alpha);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int_alpha': flow_int_alpha, 'ctrl_int_alpha': ctrl_int_alpha, 'flow_int_beta': flow_int_beta, 'ctrl_int_beta': ctrl_int_beta, 'flow_string_alpha': flow_string_alpha, 'ctrl_string_alpha': ctrl_string_alpha, 'flow_string_beta': flow_string_beta, 'ctrl_string_beta': ctrl_string_beta};
