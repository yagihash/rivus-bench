import 'package:tablelib/tablelib.dart';
import 'bench.dart';

void u0(Config cfg) {
  final c = T0Create(cfg)
      .setF0(source(0))
      .setF1(source(3))
      .setF2(1)
      .setF3(1)
      .save();
  sink(0, c.f0);
  T0Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T0Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u0(SConfig cfg) {
  final c = ST0Create(cfg)
      .setF0(sourceString(0))
      .setF1(sourceString(3))
      .setF2('a')
      .setF3('a')
      .save();
  sinkString(0, c.f0);
  ST0Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST0Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}

void u1(Config cfg) {
  T1Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  final u = T1Update(cfg)
      .where(eq('f0', 1))
      .setF0(source(1))
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  sink(1, u.f0);
  T1Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u1(SConfig cfg) {
  ST1Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  final u = ST1Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0(sourceString(1))
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  sinkString(1, u.f0);
  ST1Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}

void u2(Config cfg) {
  T2Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T2Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  final r = T2Query(cfg)
      .where(eq('f0', source(2)))
      .where(eq('f0', 1))
      .first();
  sink(2, r.f0);
}

void s_u2(SConfig cfg) {
  ST2Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST2Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  final r = ST2Query(cfg)
      .where(s_eq('f0', sourceString(2)))
      .where(s_eq('f0', 'a'))
      .first();
  sinkString(2, r.f0);
}

void u3(Config cfg) {
  T3Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T3Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T3Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u3(SConfig cfg) {
  ST3Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST3Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST3Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}

void u4(Config cfg) {
  T4Create(cfg)
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T4Update(cfg)
      .where(eq('f0', 1))
      .setF0(1)
      .setF1(1)
      .setF2(1)
      .setF3(1)
      .save();
  T4Query(cfg)
      .where(eq('f0', 1))
      .first();
}

void s_u4(SConfig cfg) {
  ST4Create(cfg)
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST4Update(cfg)
      .where(s_eq('f0', 'a'))
      .setF0('a')
      .setF1('a')
      .setF2('a')
      .setF3('a')
      .save();
  ST4Query(cfg)
      .where(s_eq('f0', 'a'))
      .first();
}
