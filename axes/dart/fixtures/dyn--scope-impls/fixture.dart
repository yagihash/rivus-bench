import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// dyn--scope-impls: for each type a flow function and its control, which differs from it in one line.

abstract class HandlerInt {
  void handle(int v);
}

class LogHInt implements HandlerInt {
  @override
  void handle(int v) {
    p('fixture.dart:12:8 LogHInt.handle');
    sink(v);
  }
}

class DropHInt implements HandlerInt {
  @override
  void handle(int v) {
    p('fixture.dart:20:8 DropHInt.handle');
    sink(20);
  }
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final s = source();
  final Zone z = Zone.current.fork(zoneValues: {#handlerInt: LogHInt()});
  z.run(() {
    p('fixture.dart:30:9 func-lit');
    (Zone.current[#handlerInt] as HandlerInt).handle(s);
  });
}

void ctrl_int() {
  p('fixture.dart:36:6 ctrl_int');
  final s = source();
  final Zone z = Zone.current.fork(zoneValues: {#handlerInt: DropHInt()});
  z.run(() {
    p('fixture.dart:40:9 func-lit');
    (Zone.current[#handlerInt] as HandlerInt).handle(s);
  });
}

abstract class HandlerString {
  void handle(String v);
}

class LogHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:52:8 LogHString.handle');
    sinkString(v);
  }
}

class DropHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:60:8 DropHString.handle');
    sinkString('c20');
  }
}

void flow_string() {
  p('fixture.dart:66:6 flow_string');
  final s = sourceString();
  final Zone z = Zone.current.fork(zoneValues: {#handlerString: LogHString()});
  z.run(() {
    p('fixture.dart:70:9 func-lit');
    (Zone.current[#handlerString] as HandlerString).handle(s);
  });
}

void ctrl_string() {
  p('fixture.dart:76:6 ctrl_string');
  final s = sourceString();
  final Zone z = Zone.current.fork(zoneValues: {#handlerString: DropHString()});
  z.run(() {
    p('fixture.dart:80:9 func-lit');
    (Zone.current[#handlerString] as HandlerString).handle(s);
  });
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
