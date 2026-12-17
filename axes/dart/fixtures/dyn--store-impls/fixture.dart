import 'package:rivus_bench_rt/rt.dart';

// dyn--store-impls: for each type a flow function and its control, which differs from it in one line.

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

class DropHInt implements HandlerInt {
  @override
  void handle(int v) {
    p('fixture.dart:19:8 DropHInt.handle');
    sink(20);
  }
}

void flow_int() {
  p('fixture.dart:25:6 flow_int');
  final reg = Expando<Object>();
  final owner = Object();
  reg[owner] = LogHInt();
  final s = source();
  (reg[owner] as HandlerInt).handle(s);
}

void ctrl_int() {
  p('fixture.dart:34:6 ctrl_int');
  final reg = Expando<Object>();
  final owner = Object();
  reg[owner] = DropHInt();
  final s = source();
  (reg[owner] as HandlerInt).handle(s);
}

abstract class HandlerString {
  void handle(String v);
}

class LogHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:49:8 LogHString.handle');
    sinkString(v);
  }
}

class DropHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:57:8 DropHString.handle');
    sinkString('c20');
  }
}

void flow_string() {
  p('fixture.dart:63:6 flow_string');
  final reg = Expando<Object>();
  final owner = Object();
  reg[owner] = LogHString();
  final s = sourceString();
  (reg[owner] as HandlerString).handle(s);
}

void ctrl_string() {
  p('fixture.dart:72:6 ctrl_string');
  final reg = Expando<Object>();
  final owner = Object();
  reg[owner] = DropHString();
  final s = sourceString();
  (reg[owner] as HandlerString).handle(s);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
