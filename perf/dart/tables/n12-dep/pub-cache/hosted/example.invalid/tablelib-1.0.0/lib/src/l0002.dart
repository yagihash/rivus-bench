import '../tablelib.dart';

class T10 {
  int f0 = 0;
  int f1 = 0;
  int f2 = 0;
  int f3 = 0;

  void assign(List<Field> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as int;
        case 'f1':
          f1 = f.value as int;
        case 'f2':
          f2 = f.value as int;
        case 'f3':
          f3 = f.value as int;
      }
    }
  }
}

class T10Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t10', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t11')]);
  }
}

class T10Create {
  T10Create(this.cfg);
  final Config cfg;
  final T10Mutation m = T10Mutation();

  T10Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T10Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T10Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T10Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T10 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T10()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T10;
  }
}

class T10Update {
  T10Update(this.cfg);
  final Config cfg;
  final T10Mutation m = T10Mutation();

  T10Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T10Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T10Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T10Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T10Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T10 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T10()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T10;
  }
}

class T10Query {
  T10Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T10Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T10 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T10()..assign(s.fields);
    }

    final s = Spec('t10', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t11')]);
    return withInters(run, cfg.inters)(s) as T10;
  }
}

class ST10 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';

  void assign(List<SField> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as String;
        case 'f1':
          f1 = f.value as String;
        case 'f2':
          f2 = f.value as String;
        case 'f3':
          f3 = f.value as String;
      }
    }
  }
}

class ST10Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t10', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t11')]);
  }
}

class ST10Create {
  ST10Create(this.cfg);
  final SConfig cfg;
  final ST10Mutation m = ST10Mutation();

  ST10Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST10Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST10Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST10Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST10 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST10()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST10;
  }
}

class ST10Update {
  ST10Update(this.cfg);
  final SConfig cfg;
  final ST10Mutation m = ST10Mutation();

  ST10Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST10Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST10Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST10Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST10Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST10 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST10()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST10;
  }
}

class ST10Query {
  ST10Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST10Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST10 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST10()..assign(s.fields);
    }

    final s = SSpec('t10', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t11')]);
    return s_withInters(run, cfg.inters)(s) as ST10;
  }
}

class T11 {
  int f0 = 0;
  int f1 = 0;
  int f2 = 0;
  int f3 = 0;

  void assign(List<Field> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as int;
        case 'f1':
          f1 = f.value as int;
        case 'f2':
          f2 = f.value as int;
        case 'f3':
          f3 = f.value as int;
      }
    }
  }
}

class T11Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t11', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t0')]);
  }
}

class T11Create {
  T11Create(this.cfg);
  final Config cfg;
  final T11Mutation m = T11Mutation();

  T11Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T11Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T11Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T11Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T11 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T11()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T11;
  }
}

class T11Update {
  T11Update(this.cfg);
  final Config cfg;
  final T11Mutation m = T11Mutation();

  T11Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T11Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T11Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T11Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T11Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T11 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T11()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T11;
  }
}

class T11Query {
  T11Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T11Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T11 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T11()..assign(s.fields);
    }

    final s = Spec('t11', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t0')]);
    return withInters(run, cfg.inters)(s) as T11;
  }
}

class ST11 {
  String f0 = '';
  String f1 = '';
  String f2 = '';
  String f3 = '';

  void assign(List<SField> fields) {
    for (final f in fields) {
      switch (f.column) {
        case 'f0':
          f0 = f.value as String;
        case 'f1':
          f1 = f.value as String;
        case 'f2':
          f2 = f.value as String;
        case 'f3':
          f3 = f.value as String;
      }
    }
  }
}

class ST11Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t11', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t0')]);
  }
}

class ST11Create {
  ST11Create(this.cfg);
  final SConfig cfg;
  final ST11Mutation m = ST11Mutation();

  ST11Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST11Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST11Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST11Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST11 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST11()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST11;
  }
}

class ST11Update {
  ST11Update(this.cfg);
  final SConfig cfg;
  final ST11Mutation m = ST11Mutation();

  ST11Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST11Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST11Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST11Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST11Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST11 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST11()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST11;
  }
}

class ST11Query {
  ST11Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST11Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST11 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST11()..assign(s.fields);
    }

    final s = SSpec('t11', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t0')]);
    return s_withInters(run, cfg.inters)(s) as ST11;
  }
}
