import 'package:rivus_bench_rt/rt.dart';

// lookup--miss: for each type a flow function and its control, which differs from it in one line.

int? lookupInt(List<(String, int)> es, String want) {
  p('fixture.dart:5:6 lookupInt');
  for (final e in es) {
    if (e.$1 == want) {
      return e.$2;
    }
  }
  return null;
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final es = [('a', source())];
  var v = lookupInt(es, 'a');
  if (v == null) {
    v = 20;
  }
  sink(v);
}

void ctrl_int() {
  p('fixture.dart:25:6 ctrl_int');
  final es = [('a', source())];
  var v = lookupInt(es, 'z');
  if (v == null) {
    v = 20;
  }
  sink(v);
}

String? lookupString(List<(String, String)> es, String want) {
  p('fixture.dart:35:9 lookupString');
  for (final e in es) {
    if (e.$1 == want) {
      return e.$2;
    }
  }
  return null;
}

void flow_string() {
  p('fixture.dart:45:6 flow_string');
  final es = [('a', sourceString())];
  var v = lookupString(es, 'a');
  if (v == null) {
    v = 'c20';
  }
  sinkString(v);
}

void ctrl_string() {
  p('fixture.dart:55:6 ctrl_string');
  final es = [('a', sourceString())];
  var v = lookupString(es, 'z');
  if (v == null) {
    v = 'c20';
  }
  sinkString(v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
