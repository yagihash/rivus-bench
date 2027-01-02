import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// origin--send-map: for each type a flow function and two controls, each of which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final c = StreamController<int>(sync: true);
  final c2 = StreamController<int>(sync: true);
  final s = source();
  final k = 20;
  final cs = {'a': c};
  c.stream.listen((v) {
    p('fixture.dart:13:19 func-lit');
    sink(v);
  });
  for (final x in cs.values) {
    x.add(s);
  }
  c2.add(k);
}

void ctrl_int() {
  p('fixture.dart:23:6 ctrl_int');
  final c = StreamController<int>(sync: true);
  final c2 = StreamController<int>(sync: true);
  final s = source();
  final k = 20;
  final cs = {'a': c};
  c2.stream.listen((v) {
    p('fixture.dart:30:20 func-lit');
    sink(v);
  });
  for (final x in cs.values) {
    x.add(s);
  }
  c2.add(k);
}

void ctrl2_int() {
  p('fixture.dart:40:6 ctrl2_int');
  final c = StreamController<int>(sync: true);
  final c2 = StreamController<int>(sync: true);
  final s = source();
  final k = 20;
  final cs = {'a': c};
  c.stream.listen((v) {
    p('fixture.dart:47:19 func-lit');
    sink(v);
  });
  for (final x in cs.values) {
    x.add(k);
  }
  c2.add(k);
}

void flow_string() {
  p('fixture.dart:57:6 flow_string');
  final c = StreamController<String>(sync: true);
  final c2 = StreamController<String>(sync: true);
  final s = sourceString();
  final k = 'c20';
  final cs = {'a': c};
  c.stream.listen((v) {
    p('fixture.dart:64:19 func-lit');
    sinkString(v);
  });
  for (final x in cs.values) {
    x.add(s);
  }
  c2.add(k);
}

void ctrl_string() {
  p('fixture.dart:74:6 ctrl_string');
  final c = StreamController<String>(sync: true);
  final c2 = StreamController<String>(sync: true);
  final s = sourceString();
  final k = 'c20';
  final cs = {'a': c};
  c2.stream.listen((v) {
    p('fixture.dart:81:20 func-lit');
    sinkString(v);
  });
  for (final x in cs.values) {
    x.add(s);
  }
  c2.add(k);
}

void ctrl2_string() {
  p('fixture.dart:91:6 ctrl2_string');
  final c = StreamController<String>(sync: true);
  final c2 = StreamController<String>(sync: true);
  final s = sourceString();
  final k = 'c20';
  final cs = {'a': c};
  c.stream.listen((v) {
    p('fixture.dart:98:19 func-lit');
    sinkString(v);
  });
  for (final x in cs.values) {
    x.add(k);
  }
  c2.add(k);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};
