import 'package:rivus_bench_rt/rt.dart';

// closure--call: for each type a flow function and its control, which differs from it in one line.

int Function() makeInt(int v) {
  p('fixture.dart:5:16 makeInt');
  return () {
    p('fixture.dart:7:10 func-lit');
    return v;
  };
}

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  final f = makeInt(source());
  final g = makeInt(20);
  sink(f());
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final f = makeInt(source());
  final g = makeInt(20);
  sink(g());
}

String Function() makeString(String v) {
  p('fixture.dart:27:19 makeString');
  return () {
    p('fixture.dart:29:10 func-lit');
    return v;
  };
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final f = makeString(sourceString());
  final g = makeString('c20');
  sinkString(f());
}

void ctrl_string() {
  p('fixture.dart:42:6 ctrl_string');
  final f = makeString(sourceString());
  final g = makeString('c20');
  sinkString(g());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
