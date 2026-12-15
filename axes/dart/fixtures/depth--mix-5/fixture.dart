import 'package:rivus_bench_rt/rt.dart';

// depth--mix-5: for each type a flow function and its control, which differs from it in one line.

class RowInt {
  int v = 20;
  int w = 30;
}

class DbInt {
  final rows = [RowInt(), RowInt()];
}

class RepoInt {
  final db = DbInt();
}

class StInt {
  final repo = RepoInt();
}

void flow_int() {
  p('fixture.dart:22:6 flow_int');
  final s = StInt();
  s.repo.db.rows[0].v = source();
  sink(s.repo.db.rows[0].v);
}

void ctrl_int() {
  p('fixture.dart:29:6 ctrl_int');
  final s = StInt();
  s.repo.db.rows[0].v = source();
  sink(s.repo.db.rows[0].w);
}

class RowString {
  String v = 'c20';
  String w = 'c30';
}

class DbString {
  final rows = [RowString(), RowString()];
}

class RepoString {
  final db = DbString();
}

class StString {
  final repo = RepoString();
}

void flow_string() {
  p('fixture.dart:53:6 flow_string');
  final s = StString();
  s.repo.db.rows[0].v = sourceString();
  sinkString(s.repo.db.rows[0].v);
}

void ctrl_string() {
  p('fixture.dart:60:6 ctrl_string');
  final s = StString();
  s.repo.db.rows[0].v = sourceString();
  sinkString(s.repo.db.rows[0].w);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
