import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// origin--send-index: for each type a flow function and two controls, each of which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final c = StreamController<int>(sync: true);
  final c2 = StreamController<int>(sync: true);
  final s = source();
  final k = 20;
  final cs = [c];
  c.stream.listen((v) {
    p('fixture.dart:13:19 func-lit');
    sink(v);
  });
  cs[0].add(s);
  c2.add(k);
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final c = StreamController<int>(sync: true);
  final c2 = StreamController<int>(sync: true);
  final s = source();
  final k = 20;
  final cs = [c];
  c2.stream.listen((v) {
    p('fixture.dart:28:20 func-lit');
    sink(v);
  });
  cs[0].add(s);
  c2.add(k);
}

void ctrl2_int() {
  p('fixture.dart:36:6 ctrl2_int');
  final c = StreamController<int>(sync: true);
  final c2 = StreamController<int>(sync: true);
  final s = source();
  final k = 20;
  final cs = [c];
  c.stream.listen((v) {
    p('fixture.dart:43:19 func-lit');
    sink(v);
  });
  cs[0].add(k);
  c2.add(k);
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final c = StreamController<String>(sync: true);
  final c2 = StreamController<String>(sync: true);
  final s = sourceString();
  final k = 'c20';
  final cs = [c];
  c.stream.listen((v) {
    p('fixture.dart:58:19 func-lit');
    sinkString(v);
  });
  cs[0].add(s);
  c2.add(k);
}

void ctrl_string() {
  p('fixture.dart:66:6 ctrl_string');
  final c = StreamController<String>(sync: true);
  final c2 = StreamController<String>(sync: true);
  final s = sourceString();
  final k = 'c20';
  final cs = [c];
  c2.stream.listen((v) {
    p('fixture.dart:73:20 func-lit');
    sinkString(v);
  });
  cs[0].add(s);
  c2.add(k);
}

void ctrl2_string() {
  p('fixture.dart:81:6 ctrl2_string');
  final c = StreamController<String>(sync: true);
  final c2 = StreamController<String>(sync: true);
  final s = sourceString();
  final k = 'c20';
  final cs = [c];
  c.stream.listen((v) {
    p('fixture.dart:88:19 func-lit');
    sinkString(v);
  });
  cs[0].add(k);
  c2.add(k);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
