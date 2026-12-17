import 'package:rivus_bench_rt/rt.dart';

// dyn--store-direct: for each type a flow function and its control, which differs from it in one line.

abstract class HandlerInt {
  void handle(int v);
}

class LogHInt implements HandlerInt {
  @override
  void handle(int v) {
    p('fixture.dart:11:8 LogHInt.handle');
    sink(v);
  }
}

void flow_int() {
  p('fixture.dart:17:6 flow_int');
  final reg = Expando<Object>();
  final owner = Object();
  reg[owner] = LogHInt();
  final s = source();
  (reg[owner] as HandlerInt).handle(s);
}

void ctrl_int() {
  p('fixture.dart:26:6 ctrl_int');
  final reg = Expando<Object>();
  final owner = Object();
  reg[owner] = LogHInt();
  final s = source();
  (reg[owner] as HandlerInt).handle(20);
}

abstract class HandlerString {
  void handle(String v);
}

class LogHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:41:8 LogHString.handle');
    sinkString(v);
  }
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final reg = Expando<Object>();
  final owner = Object();
  reg[owner] = LogHString();
  final s = sourceString();
  (reg[owner] as HandlerString).handle(s);
}

void ctrl_string() {
  p('fixture.dart:56:6 ctrl_string');
  final reg = Expando<Object>();
  final owner = Object();
  reg[owner] = LogHString();
  final s = sourceString();
  (reg[owner] as HandlerString).handle('c20');
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
