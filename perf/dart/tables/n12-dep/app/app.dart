import 'package:tablelib/tablelib.dart';

class AppDriver implements Driver {
  @override
  Object store(String column, Object v) => v;

  @override
  void join(String table) {}

  @override
  Object first(Selector s) => s.args[0];
}

Mutator hook0(Mutator next) =>
    (m) => next(m);

Mutator hook1(Mutator next) =>
    (m) => next(m);

Querier intercept(Querier next) =>
    (s) => next(s);

Config newConfig() {
  final hooks = <Hook>[
    hook0,
    hook1,
  ];
  return Config(AppDriver(), hooks, [intercept]);
}

class SAppDriver implements SDriver {
  @override
  Object store(String column, Object v) => v;

  @override
  void join(String table) {}

  @override
  Object first(SSelector s) => s.args[0];
}

SMutator s_hook0(SMutator next) =>
    (m) => next(m);

SMutator s_hook1(SMutator next) =>
    (m) => next(m);

SQuerier s_intercept(SQuerier next) =>
    (s) => next(s);

SConfig s_newConfig() {
  final hooks = <SHook>[
    s_hook0,
    s_hook1,
  ];
  return SConfig(SAppDriver(), hooks, [s_intercept]);
}
