import 'package:rivus_bench_rt/rt.dart';

// closure--cap-object: for each type a flow function and two controls, each of which differs from it in one line.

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
    return r;
  };
  sink(f().data);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final s = source();
  final k = 20;
  final r = RecInt(s, k);
  final f = () {
    p('fixture.dart:28:13 func-lit');
    return r;
  };
  sink(f().tenant);
}

void ctrl2_int() {
  p('fixture.dart:35:6 ctrl2_int');
  final s = source();
  final k = 20;
  final r = RecInt(k, s);
  final f = () {
    p('fixture.dart:40:13 func-lit');
    return r;
  };
  sink(f().data);
}

class RecString {
  final String data;
  final String tenant;
  RecString(this.data, this.tenant);
}

void flow_string() {
  p('fixture.dart:53:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(s, k);
  final f = () {
    p('fixture.dart:58:13 func-lit');
    return r;
  };
  sinkString(f().data);
}

void ctrl_string() {
  p('fixture.dart:65:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(s, k);
  final f = () {
    p('fixture.dart:70:13 func-lit');
    return r;
  };
  sinkString(f().tenant);
}

void ctrl2_string() {
  p('fixture.dart:77:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(k, s);
  final f = () {
    p('fixture.dart:82:13 func-lit');
    return r;
  };
  sinkString(f().data);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
