import 'dart:async';
import 'package:rivus_bench_rt/rt.dart';

// late--method-task: for each type a flow function and its control, which differs from it in one line.

class JobInt {
  int a;
  JobInt(this.a);

  Future<void> run(Future<void> gate) async {
    p('fixture.dart:10:16 JobInt.run');
    await gate;
    sink(a);
  }
}

Future<void> flow_int() async {
  p('fixture.dart:17:14 flow_int');
  final o = JobInt(20);
  final q = JobInt(20);
  final gate = Completer<void>();
  final done = o.run(gate.future);
  o.a = source();
  gate.complete();
  await done;
}

Future<void> ctrl_int() async {
  p('fixture.dart:28:14 ctrl_int');
  final o = JobInt(20);
  final q = JobInt(20);
  final gate = Completer<void>();
  final done = o.run(gate.future);
  q.a = source();
  gate.complete();
  await done;
}

class JobString {
  String a;
  JobString(this.a);

  Future<void> run(Future<void> gate) async {
    p('fixture.dart:43:16 JobString.run');
    await gate;
    sinkString(a);
  }
}

Future<void> flow_string() async {
  p('fixture.dart:50:14 flow_string');
  final o = JobString('c20');
  final q = JobString('c20');
  final gate = Completer<void>();
  final done = o.run(gate.future);
  o.a = sourceString();
  gate.complete();
  await done;
}

Future<void> ctrl_string() async {
  p('fixture.dart:61:14 ctrl_string');
  final o = JobString('c20');
  final q = JobString('c20');
  final gate = Completer<void>();
  final done = o.run(gate.future);
  q.a = sourceString();
  gate.complete();
  await done;
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
