import 'package:rivus_bench_rt/rt.dart';

// closure--pair-ret: for each type a flow function and its control, which differs from it in one line.

(void Function(int), int Function()) mkInt() {
  p('fixture.dart:5:38 mkInt');
  late int v;
  final set = (int x) {
    p('fixture.dart:8:15 func-lit');
    v = x;
  };
  final get = () {
    p('fixture.dart:12:15 func-lit');
    return v;
  };
  return (set, get);
}

void flow_int() {
  p('fixture.dart:19:6 flow_int');
  final (set, get) = mkInt();
  final (set2, get2) = mkInt();
  set(source());
  set2(20);
  sink(get());
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final (set, get) = mkInt();
  final (set2, get2) = mkInt();
  set(source());
  set2(20);
  sink(get2());
}

(void Function(String), String Function()) mkString() {
  p('fixture.dart:37:44 mkString');
  late String v;
  final set = (String x) {
    p('fixture.dart:40:15 func-lit');
    v = x;
  };
  final get = () {
    p('fixture.dart:44:15 func-lit');
    return v;
  };
  return (set, get);
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final (set, get) = mkString();
  final (set2, get2) = mkString();
  set(sourceString());
  set2('c20');
  sinkString(get());
}

void ctrl_string() {
  p('fixture.dart:60:6 ctrl_string');
  final (set, get) = mkString();
  final (set2, get2) = mkString();
  set(sourceString());
  set2('c20');
  sinkString(get2());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
