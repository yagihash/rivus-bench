import 'package:rivus_bench_rt/rt.dart';

// closure--cap-two: for each type a flow function and two controls, each of which differs from it in one line.

class RecInt {
  final int data;
  final int tenant;
  RecInt(this.data, this.tenant);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final s = source();
  final k = 20;
  final r = RecInt(s, k);
  final f = () {
    p('fixture.dart:16:13 func-lit');
    return r.data;
  };
  final g = () {
    p('fixture.dart:20:13 func-lit');
    return r.tenant;
  };
  sink(f());
}

void ctrl_int() {
  p('fixture.dart:27:6 ctrl_int');
  final s = source();
  final k = 20;
  final r = RecInt(s, k);
  final f = () {
    p('fixture.dart:32:13 func-lit');
    return r.data;
  };
  final g = () {
    p('fixture.dart:36:13 func-lit');
    return r.tenant;
  };
  sink(g());
}

void ctrl2_int() {
  p('fixture.dart:43:6 ctrl2_int');
  final s = source();
  final k = 20;
  final r = RecInt(k, s);
  final f = () {
    p('fixture.dart:48:13 func-lit');
    return r.data;
  };
  final g = () {
    p('fixture.dart:52:13 func-lit');
    return r.tenant;
  };
  sink(f());
}

class RecString {
  final String data;
  final String tenant;
  RecString(this.data, this.tenant);
}

void flow_string() {
  p('fixture.dart:65:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(s, k);
  final f = () {
    p('fixture.dart:70:13 func-lit');
    return r.data;
  };
  final g = () {
    p('fixture.dart:74:13 func-lit');
    return r.tenant;
  };
  sinkString(f());
}

void ctrl_string() {
  p('fixture.dart:81:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(s, k);
  final f = () {
    p('fixture.dart:86:13 func-lit');
    return r.data;
  };
  final g = () {
    p('fixture.dart:90:13 func-lit');
    return r.tenant;
  };
  sinkString(g());
}

void ctrl2_string() {
  p('fixture.dart:97:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(k, s);
  final f = () {
    p('fixture.dart:102:13 func-lit');
    return r.data;
  };
  final g = () {
    p('fixture.dart:106:13 func-lit');
    return r.tenant;
  };
  sinkString(f());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
