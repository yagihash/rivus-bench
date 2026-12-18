import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// dyn--scope-split: for each type a flow function and its control, which differs from it in one line.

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

void serveInt(int v) {
  p('fixture.dart:18:6 serveInt');
  (Zone.current[#handlerInt] as HandlerInt).handle(v);
}

void mwInt(void Function() next) {
  p('fixture.dart:23:6 mwInt');
  final Zone z = Zone.current.fork(zoneValues: {#handlerInt: LogHInt()});
  z.run(next);
}

void flow_int() {
  p('fixture.dart:29:6 flow_int');
  final s = source();
  mwInt(() {
    p('fixture.dart:32:9 func-lit');
    serveInt(s);
  });
}

void ctrl_int() {
  p('fixture.dart:38:6 ctrl_int');
  final s = source();
  mwInt(() {
    p('fixture.dart:41:9 func-lit');
    serveInt(20);
  });
}

abstract class HandlerString {
  void handle(String v);
}

class LogHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:53:8 LogHString.handle');
    sinkString(v);
  }
}

void serveString(String v) {
  p('fixture.dart:59:6 serveString');
  (Zone.current[#handlerString] as HandlerString).handle(v);
}

void mwString(void Function() next) {
  p('fixture.dart:64:6 mwString');
  final Zone z = Zone.current.fork(zoneValues: {#handlerString: LogHString()});
  z.run(next);
}

void flow_string() {
  p('fixture.dart:70:6 flow_string');
  final s = sourceString();
  mwString(() {
    p('fixture.dart:73:12 func-lit');
    serveString(s);
  });
}

void ctrl_string() {
  p('fixture.dart:79:6 ctrl_string');
  final s = sourceString();
  mwString(() {
    p('fixture.dart:82:12 func-lit');
    serveString('c20');
  });
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
