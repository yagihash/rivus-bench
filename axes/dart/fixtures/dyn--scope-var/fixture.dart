import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// dyn--scope-var: for each type a flow function and its control, which differs from it in one line.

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

void flow_int() {
  p('fixture.dart:18:6 flow_int');
  final s = source();
  final Zone z = Zone.current.fork(zoneValues: {#handlerInt: LogHInt()});
  z.run(() {
    p('fixture.dart:22:9 func-lit');
    final h = Zone.current[#handlerInt] as HandlerInt;
    h.handle(s);
  });
}

void ctrl_int() {
  p('fixture.dart:29:6 ctrl_int');
  final s = source();
  final Zone z = Zone.current.fork(zoneValues: {#handlerInt: LogHInt()});
  z.run(() {
    p('fixture.dart:33:9 func-lit');
    final h = Zone.current[#handlerInt] as HandlerInt;
    h.handle(20);
  });
}

abstract class HandlerString {
  void handle(String v);
}

class LogHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:46:8 LogHString.handle');
    sinkString(v);
  }
}

void flow_string() {
  p('fixture.dart:52:6 flow_string');
  final s = sourceString();
  final Zone z = Zone.current.fork(zoneValues: {#handlerString: LogHString()});
  z.run(() {
    p('fixture.dart:56:9 func-lit');
    final h = Zone.current[#handlerString] as HandlerString;
    h.handle(s);
  });
}

void ctrl_string() {
  p('fixture.dart:63:6 ctrl_string');
  final s = sourceString();
  final Zone z = Zone.current.fork(zoneValues: {#handlerString: LogHString()});
  z.run(() {
    p('fixture.dart:67:9 func-lit');
    final h = Zone.current[#handlerString] as HandlerString;
    h.handle('c20');
  });
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
