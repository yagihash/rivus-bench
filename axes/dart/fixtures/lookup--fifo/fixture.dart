import 'package:rivus_bench_rt/rt.dart';

// lookup--fifo: for each type a flow function and its control, which differs from it in one line.

class FifoInt {
  final List<int> buf = [];
  int pos = 0;

  void push(int v) {
    p('fixture.dart:9:8 FifoInt.push');
    buf.add(v);
  }

  int pop() {
    p('fixture.dart:14:7 FifoInt.pop');
    final v = buf[pos];
    pos++;
    return v;
  }
}

void flow_int() {
  p('fixture.dart:22:6 flow_int');
  final c = FifoInt();
  c.push(source());
  c.push(20);
  final a = c.pop();
  final b = c.pop();
  sink(a);
}

void ctrl_int() {
  p('fixture.dart:32:6 ctrl_int');
  final c = FifoInt();
  c.push(source());
  c.push(20);
  final a = c.pop();
  final b = c.pop();
  sink(b);
}

class FifoString {
  final List<String> buf = [];
  int pos = 0;

  void push(String v) {
    p('fixture.dart:46:8 FifoString.push');
    buf.add(v);
  }

  String pop() {
    p('fixture.dart:51:10 FifoString.pop');
    final v = buf[pos];
    pos++;
    return v;
  }
}

void flow_string() {
  p('fixture.dart:59:6 flow_string');
  final c = FifoString();
  c.push(sourceString());
  c.push('c20');
  final a = c.pop();
  final b = c.pop();
  sinkString(a);
}

void ctrl_string() {
  p('fixture.dart:69:6 ctrl_string');
  final c = FifoString();
  c.push(sourceString());
  c.push('c20');
  final a = c.pop();
  final b = c.pop();
  sinkString(b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
