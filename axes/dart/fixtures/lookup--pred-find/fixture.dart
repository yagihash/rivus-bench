import 'package:rivus_bench_rt/rt.dart';

// lookup--pred-find: for each type a flow function and its control, which differs from it in one line.

class EntInt {
  final int key;
  final int v;
  EntInt(this.key, this.v);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final q = source();
  final List<EntInt> es = [EntInt(20, q), EntInt(30, 20)];
  final hit = es.firstWhere((e) {
    p('fixture.dart:15:29 func-lit');
    return e.key != q;
  });
  sink(hit.v);
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final q = source();
  final List<EntInt> es = [EntInt(20, 30), EntInt(30, 20)];
  final hit = es.firstWhere((e) {
    p('fixture.dart:26:29 func-lit');
    return e.key != q;
  });
  sink(hit.v);
}

class EntString {
  final String key;
  final String v;
  EntString(this.key, this.v);
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final q = sourceString();
  final List<EntString> es = [EntString('c20', q), EntString('c30', 'c20')];
  final hit = es.firstWhere((e) {
    p('fixture.dart:43:29 func-lit');
    return e.key != q;
  });
  sinkString(hit.v);
}

void ctrl_string() {
  p('fixture.dart:50:6 ctrl_string');
  final q = sourceString();
  final List<EntString> es = [EntString('c20', 'c30'), EntString('c30', 'c20')];
  final hit = es.firstWhere((e) {
    p('fixture.dart:54:29 func-lit');
    return e.key != q;
  });
  sinkString(hit.v);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
