import 'package:rivus_bench_rt/rt.dart';

// dyn--store-split: for each type a flow function and its control, which differs from it in one line.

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

void putInt(Expando<Object> reg, Object owner) {
  p('fixture.dart:17:6 putInt');
  reg[owner] = LogHInt();
}

void runInt(Expando<Object> reg, Object owner, int v) {
  p('fixture.dart:22:6 runInt');
  (reg[owner] as HandlerInt).handle(v);
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final reg = Expando<Object>();
  final owner = Object();
  putInt(reg, owner);
  final s = source();
  runInt(reg, owner, s);
}

void ctrl_int() {
  p('fixture.dart:36:6 ctrl_int');
  final reg = Expando<Object>();
  final owner = Object();
  putInt(reg, owner);
  final s = source();
  runInt(reg, owner, 20);
}

abstract class HandlerString {
  void handle(String v);
}

class LogHString implements HandlerString {
  @override
  void handle(String v) {
    p('fixture.dart:51:8 LogHString.handle');
    sinkString(v);
  }
}

void putString(Expando<Object> reg, Object owner) {
  p('fixture.dart:57:6 putString');
  reg[owner] = LogHString();
}

void runString(Expando<Object> reg, Object owner, String v) {
  p('fixture.dart:62:6 runString');
  (reg[owner] as HandlerString).handle(v);
}

void flow_string() {
  p('fixture.dart:67:6 flow_string');
  final reg = Expando<Object>();
  final owner = Object();
  putString(reg, owner);
  final s = sourceString();
  runString(reg, owner, s);
}

void ctrl_string() {
  p('fixture.dart:76:6 ctrl_string');
  final reg = Expando<Object>();
  final owner = Object();
  putString(reg, owner);
  final s = sourceString();
  runString(reg, owner, 'c20');
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
