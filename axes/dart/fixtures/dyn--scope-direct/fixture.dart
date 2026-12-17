import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// dyn--scope-direct: for each type a flow function and its control, which differs from it in one line.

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
    (Zone.current[#handlerInt] as HandlerInt).handle(s);
  });
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final s = source();
  final Zone z = Zone.current.fork(zoneValues: {#handlerInt: LogHInt()});
  z.run(() {
    p('fixture.dart:32:9 func-lit');
    (Zone.current[#handlerInt] as HandlerInt).handle(20);
  });
}

abstract class HandlerString {
  void handle(String v);
}

class LogHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:44:8 LogHString.handle');
    sinkString(v);
  }
}

void flow_string() {
  p('fixture.dart:50:6 flow_string');
  final s = sourceString();
  final Zone z = Zone.current.fork(zoneValues: {#handlerString: LogHString()});
  z.run(() {
    p('fixture.dart:54:9 func-lit');
    (Zone.current[#handlerString] as HandlerString).handle(s);
  });
}

void ctrl_string() {
  p('fixture.dart:60:6 ctrl_string');
  final s = sourceString();
  final Zone z = Zone.current.fork(zoneValues: {#handlerString: LogHString()});
  z.run(() {
    p('fixture.dart:64:9 func-lit');
    (Zone.current[#handlerString] as HandlerString).handle('c20');
  });
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
