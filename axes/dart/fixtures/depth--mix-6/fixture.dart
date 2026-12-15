import 'package:rivus_bench_rt/rt.dart';

// depth--mix-6: for each type a flow function and its control, which differs from it in one line.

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

class AppInt {
  final repo = RepoInt();
}

class StInt {
  final app = AppInt();
}

void flow_int() {
  p('fixture.dart:26:6 flow_int');
  final s = StInt();
  s.app.repo.db.rows[0].v = source();
  sink(s.app.repo.db.rows[0].v);
}

void ctrl_int() {
  p('fixture.dart:33:6 ctrl_int');
  final s = StInt();
  s.app.repo.db.rows[0].v = source();
  sink(s.app.repo.db.rows[0].w);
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

class AppString {
  final repo = RepoString();
}

class StString {
  final app = AppString();
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  final s = StString();
  s.app.repo.db.rows[0].v = sourceString();
  sinkString(s.app.repo.db.rows[0].v);
}

void ctrl_string() {
  p('fixture.dart:68:6 ctrl_string');
  final s = StString();
  s.app.repo.db.rows[0].v = sourceString();
  sinkString(s.app.repo.db.rows[0].w);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};
