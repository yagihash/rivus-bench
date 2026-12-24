abstract interface class Driver {
  Object store(String column, Object v);
  void join(String table);
  Object first(Selector s);
}

class Selector {
  Selector(this.table);
  final String table;
  final List<String> columns = [];
  final List<Object> args = [];
}

typedef Pred = void Function(Selector);

Pred eq(String column, Object v) => (s) {
  s.columns.add(column);
  s.args.add(v);
};

class Field {
  Field(this.column, this.value);
  final String column;
  Object value;
}

class Edge {
  Edge(this.table);
  final String table;
}

class Spec {
  Spec(this.table, {this.query = false, required this.fields, required this.preds, required this.edges});
  final String table;
  final bool query;
  final List<Field> fields;
  final List<Pred> preds;
  final List<Edge> edges;
}

abstract interface class Mutation {
  Spec spec();
}

typedef Mutator = Object Function(Mutation);
typedef Querier = Object Function(Spec);
typedef Hook = Mutator Function(Mutator);
typedef Interceptor = Querier Function(Querier);

class Config {
  Config(this.driver, this.hooks, this.inters);
  final Driver driver;
  final List<Hook> hooks;
  final List<Interceptor> inters;
}

Mutator withHooks(Mutator exec, List<Hook> hooks) {
  var next = exec;
  for (var i = hooks.length - 1; i >= 0; i--) {
    next = hooks[i](next);
  }
  return next;
}

Querier withInters(Querier q, List<Interceptor> inters) {
  var next = q;
  for (var i = inters.length - 1; i >= 0; i--) {
    next = inters[i](next);
  }
  return next;
}

void execute(Driver d, Spec s) {
  final sel = Selector(s.table);
  for (final p in s.preds) {
    p(sel);
  }
  for (final e in s.edges) {
    d.join(e.table);
  }
  if (s.query) {
    s.fields[0].value = d.first(sel);
  }
  for (final f in s.fields) {
    f.value = d.store(f.column, f.value);
  }
}

abstract interface class SDriver {
  Object store(String column, Object v);
  void join(String table);
  Object first(SSelector s);
}

class SSelector {
  SSelector(this.table);
  final String table;
  final List<String> columns = [];
  final List<Object> args = [];
}

typedef SPred = void Function(SSelector);

SPred s_eq(String column, Object v) => (s) {
  s.columns.add(column);
  s.args.add(v);
};

class SField {
  SField(this.column, this.value);
  final String column;
  Object value;
}

class SEdge {
  SEdge(this.table);
  final String table;
}

class SSpec {
  SSpec(this.table, {this.query = false, required this.fields, required this.preds, required this.edges});
  final String table;
  final bool query;
  final List<SField> fields;
  final List<SPred> preds;
  final List<SEdge> edges;
}

abstract interface class SMutation {
  SSpec spec();
}

typedef SMutator = Object Function(SMutation);
typedef SQuerier = Object Function(SSpec);
typedef SHook = SMutator Function(SMutator);
typedef SInterceptor = SQuerier Function(SQuerier);

class SConfig {
  SConfig(this.driver, this.hooks, this.inters);
  final SDriver driver;
  final List<SHook> hooks;
  final List<SInterceptor> inters;
}

SMutator s_withHooks(SMutator exec, List<SHook> hooks) {
  var next = exec;
  for (var i = hooks.length - 1; i >= 0; i--) {
    next = hooks[i](next);
  }
  return next;
}

SQuerier s_withInters(SQuerier q, List<SInterceptor> inters) {
  var next = q;
  for (var i = inters.length - 1; i >= 0; i--) {
    next = inters[i](next);
  }
  return next;
}

void s_execute(SDriver d, SSpec s) {
  final sel = SSelector(s.table);
  for (final p in s.preds) {
    p(sel);
  }
  for (final e in s.edges) {
    d.join(e.table);
  }
  if (s.query) {
    s.fields[0].value = d.first(sel);
  }
  for (final f in s.fields) {
    f.value = d.store(f.column, f.value);
  }
}

class T0 {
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

class T0Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t0', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t1')]);
  }
}

class T0Create {
  T0Create(this.cfg);
  final Config cfg;
  final T0Mutation m = T0Mutation();

  T0Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T0Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T0Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T0Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T0 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T0()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T0;
  }
}

class T0Update {
  T0Update(this.cfg);
  final Config cfg;
  final T0Mutation m = T0Mutation();

  T0Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T0Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T0Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T0Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T0Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T0 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T0()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T0;
  }
}

class T0Query {
  T0Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T0Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T0 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T0()..assign(s.fields);
    }

    final s = Spec('t0', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t1')]);
    return withInters(run, cfg.inters)(s) as T0;
  }
}

class ST0 {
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

class ST0Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t0', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t1')]);
  }
}

class ST0Create {
  ST0Create(this.cfg);
  final SConfig cfg;
  final ST0Mutation m = ST0Mutation();

  ST0Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST0Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST0Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST0Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST0 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST0()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST0;
  }
}

class ST0Update {
  ST0Update(this.cfg);
  final SConfig cfg;
  final ST0Mutation m = ST0Mutation();

  ST0Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST0Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST0Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST0Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST0Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST0 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST0()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST0;
  }
}

class ST0Query {
  ST0Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST0Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST0 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST0()..assign(s.fields);
    }

    final s = SSpec('t0', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t1')]);
    return s_withInters(run, cfg.inters)(s) as ST0;
  }
}

class T1 {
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

class T1Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t1', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t2')]);
  }
}

class T1Create {
  T1Create(this.cfg);
  final Config cfg;
  final T1Mutation m = T1Mutation();

  T1Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T1Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T1Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T1Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T1 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T1()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T1;
  }
}

class T1Update {
  T1Update(this.cfg);
  final Config cfg;
  final T1Mutation m = T1Mutation();

  T1Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T1Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T1Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T1Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T1Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T1 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T1()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T1;
  }
}

class T1Query {
  T1Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T1Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T1 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T1()..assign(s.fields);
    }

    final s = Spec('t1', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t2')]);
    return withInters(run, cfg.inters)(s) as T1;
  }
}

class ST1 {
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

class ST1Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t1', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t2')]);
  }
}

class ST1Create {
  ST1Create(this.cfg);
  final SConfig cfg;
  final ST1Mutation m = ST1Mutation();

  ST1Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST1Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST1Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST1Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST1 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST1()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST1;
  }
}

class ST1Update {
  ST1Update(this.cfg);
  final SConfig cfg;
  final ST1Mutation m = ST1Mutation();

  ST1Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST1Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST1Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST1Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST1Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST1 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST1()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST1;
  }
}

class ST1Query {
  ST1Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST1Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST1 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST1()..assign(s.fields);
    }

    final s = SSpec('t1', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t2')]);
    return s_withInters(run, cfg.inters)(s) as ST1;
  }
}

class T2 {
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

class T2Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t2', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t3')]);
  }
}

class T2Create {
  T2Create(this.cfg);
  final Config cfg;
  final T2Mutation m = T2Mutation();

  T2Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T2Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T2Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T2Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T2 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T2()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T2;
  }
}

class T2Update {
  T2Update(this.cfg);
  final Config cfg;
  final T2Mutation m = T2Mutation();

  T2Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T2Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T2Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T2Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T2Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T2 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T2()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T2;
  }
}

class T2Query {
  T2Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T2Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T2 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T2()..assign(s.fields);
    }

    final s = Spec('t2', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t3')]);
    return withInters(run, cfg.inters)(s) as T2;
  }
}

class ST2 {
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

class ST2Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t2', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t3')]);
  }
}

class ST2Create {
  ST2Create(this.cfg);
  final SConfig cfg;
  final ST2Mutation m = ST2Mutation();

  ST2Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST2Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST2Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST2Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST2 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST2()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST2;
  }
}

class ST2Update {
  ST2Update(this.cfg);
  final SConfig cfg;
  final ST2Mutation m = ST2Mutation();

  ST2Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST2Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST2Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST2Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST2Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST2 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST2()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST2;
  }
}

class ST2Query {
  ST2Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST2Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST2 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST2()..assign(s.fields);
    }

    final s = SSpec('t2', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t3')]);
    return s_withInters(run, cfg.inters)(s) as ST2;
  }
}

class T3 {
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

class T3Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t3', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t4')]);
  }
}

class T3Create {
  T3Create(this.cfg);
  final Config cfg;
  final T3Mutation m = T3Mutation();

  T3Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T3Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T3Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T3Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T3 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T3()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T3;
  }
}

class T3Update {
  T3Update(this.cfg);
  final Config cfg;
  final T3Mutation m = T3Mutation();

  T3Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T3Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T3Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T3Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T3Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T3 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T3()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T3;
  }
}

class T3Query {
  T3Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T3Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T3 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T3()..assign(s.fields);
    }

    final s = Spec('t3', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t4')]);
    return withInters(run, cfg.inters)(s) as T3;
  }
}

class ST3 {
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

class ST3Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t3', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t4')]);
  }
}

class ST3Create {
  ST3Create(this.cfg);
  final SConfig cfg;
  final ST3Mutation m = ST3Mutation();

  ST3Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST3Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST3Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST3Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST3 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST3()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST3;
  }
}

class ST3Update {
  ST3Update(this.cfg);
  final SConfig cfg;
  final ST3Mutation m = ST3Mutation();

  ST3Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST3Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST3Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST3Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST3Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST3 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST3()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST3;
  }
}

class ST3Query {
  ST3Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST3Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST3 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST3()..assign(s.fields);
    }

    final s = SSpec('t3', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t4')]);
    return s_withInters(run, cfg.inters)(s) as ST3;
  }
}

class T4 {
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

class T4Mutation implements Mutation {
  int? f0;
  int? f1;
  int? f2;
  int? f3;
  final List<Pred> preds = [];

  @override
  Spec spec() {
    return Spec('t4', fields: [
      if (f0 case final v?) Field('f0', v),
      if (f1 case final v?) Field('f1', v),
      if (f2 case final v?) Field('f2', v),
      if (f3 case final v?) Field('f3', v),
    ], preds: preds, edges: [Edge('t5')]);
  }
}

class T4Create {
  T4Create(this.cfg);
  final Config cfg;
  final T4Mutation m = T4Mutation();

  T4Create setF0(int v) {
    m.f0 = v;
    return this;
  }

  T4Create setF1(int v) {
    m.f1 = v;
    return this;
  }

  T4Create setF2(int v) {
    m.f2 = v;
    return this;
  }

  T4Create setF3(int v) {
    m.f3 = v;
    return this;
  }

  T4 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T4()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T4;
  }
}

class T4Update {
  T4Update(this.cfg);
  final Config cfg;
  final T4Mutation m = T4Mutation();

  T4Update where(Pred p) {
    m.preds.add(p);
    return this;
  }

  T4Update setF0(int v) {
    m.f0 = v;
    return this;
  }

  T4Update setF1(int v) {
    m.f1 = v;
    return this;
  }

  T4Update setF2(int v) {
    m.f2 = v;
    return this;
  }

  T4Update setF3(int v) {
    m.f3 = v;
    return this;
  }

  T4 save() {
    Object exec(Mutation mutation) {
      final s = mutation.spec();
      execute(cfg.driver, s);
      return T4()..assign(s.fields);
    }

    return withHooks(exec, cfg.hooks)(m) as T4;
  }
}

class T4Query {
  T4Query(this.cfg);
  final Config cfg;
  final List<Pred> preds = [];

  T4Query where(Pred p) {
    preds.add(p);
    return this;
  }

  T4 first() {
    Object run(Spec s) {
      execute(cfg.driver, s);
      return T4()..assign(s.fields);
    }

    final s = Spec('t4', query: true, fields: [
      Field('f0', 0),
      Field('f1', 0),
      Field('f2', 0),
      Field('f3', 0),
    ], preds: preds, edges: [Edge('t5')]);
    return withInters(run, cfg.inters)(s) as T4;
  }
}

class ST4 {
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

class ST4Mutation implements SMutation {
  String? f0;
  String? f1;
  String? f2;
  String? f3;
  final List<SPred> preds = [];

  @override
  SSpec spec() {
    return SSpec('t4', fields: [
      if (f0 case final v?) SField('f0', v),
      if (f1 case final v?) SField('f1', v),
      if (f2 case final v?) SField('f2', v),
      if (f3 case final v?) SField('f3', v),
    ], preds: preds, edges: [SEdge('t5')]);
  }
}

class ST4Create {
  ST4Create(this.cfg);
  final SConfig cfg;
  final ST4Mutation m = ST4Mutation();

  ST4Create setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST4Create setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST4Create setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST4Create setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST4 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST4()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST4;
  }
}

class ST4Update {
  ST4Update(this.cfg);
  final SConfig cfg;
  final ST4Mutation m = ST4Mutation();

  ST4Update where(SPred p) {
    m.preds.add(p);
    return this;
  }

  ST4Update setF0(String v) {
    m.f0 = v;
    return this;
  }

  ST4Update setF1(String v) {
    m.f1 = v;
    return this;
  }

  ST4Update setF2(String v) {
    m.f2 = v;
    return this;
  }

  ST4Update setF3(String v) {
    m.f3 = v;
    return this;
  }

  ST4 save() {
    Object exec(SMutation mutation) {
      final s = mutation.spec();
      s_execute(cfg.driver, s);
      return ST4()..assign(s.fields);
    }

    return s_withHooks(exec, cfg.hooks)(m) as ST4;
  }
}

class ST4Query {
  ST4Query(this.cfg);
  final SConfig cfg;
  final List<SPred> preds = [];

  ST4Query where(SPred p) {
    preds.add(p);
    return this;
  }

  ST4 first() {
    Object run(SSpec s) {
      s_execute(cfg.driver, s);
      return ST4()..assign(s.fields);
    }

    final s = SSpec('t4', query: true, fields: [
      SField('f0', ''),
      SField('f1', ''),
      SField('f2', ''),
      SField('f3', ''),
    ], preds: preds, edges: [SEdge('t5')]);
    return s_withInters(run, cfg.inters)(s) as ST4;
  }
}
