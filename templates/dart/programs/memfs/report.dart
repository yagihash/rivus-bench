// The visitor pipeline of a walk: a walk calls one visit for each entry, and the decorators wrap a visit in another one. The pipeline is
// built by a fold over a list of decorators, not written nested; each decorator returns a closure that captures the next one. A quota is a
// stage that carries a value with a field, and a manifest is a maker that returns closures that return closures.
import 'model.dart';
import 'tree.dart';

/// What a walk calls for each entry.
typedef Visit = void Function(Entry e);

/// Wraps a visit in another one.
typedef Decorator = Visit Function(Visit next);

/// Wraps the base visit in the decorators, the first of the list outermost.
Visit build(Visit base, List<Decorator> ds) {
  {{probe}}
  var v = base;
  for (var i = ds.length - 1; i >= 0; i--) {
    v = ds[i](v);
  }
  return v;
}

/// Passes on the entries that have a name.
Decorator filter() {
  {{probe}}
  return (next) {
    {{probe}}
    return (e) {
      {{probe}}
      if (e.name != '') {
        next(e);
      }
    };
  };
}

/// A count that a decorator keeps.
class Counter {
  int n = 0;

  Counter() {
    {{probe}}
  }
}

/// Counts the entries that it passes on.
Decorator count(Counter c) {
  {{probe}}
  return (next) {
    {{probe}}
    return (e) {
      {{probe}}
      c.n++;
      next(e);
    };
  };
}

/// Passes on the entries that are not called skip.
Decorator gate(String skip) {
  {{probe}}
  return (next) {
    {{probe}}
    return (e) {
      {{probe}}
      if (e.name != skip) {
        next(e);
      }
    };
  };
}

/// Writes the label and the name of each entry to the audit line, and passes it on.
Decorator label(Out out, String label) {
  {{probe}}
  return (next) {
    {{probe}}
    return (e) {
      {{probe}}
      out.{{layer "lbo"}}audit(label + ':' + e.name);
      next(e);
    };
  };
}

/// A limit that a stage reports.
class Quota {
  final String limit;

  Quota(this.limit) {
    {{probe}}
  }
}

/// A decorator with a name; a list of stages is what a caller picks from.
class Stage {
  final String name;
  final Decorator apply;

  Stage(this.name, this.apply) {
    {{probe}}
  }
}

/// A stage that writes the limit of its quota for each entry.
Stage quotaStage(Out out, Quota q) {
  {{probe}}
  return Stage('quota', (next) {
    {{probe}}
    return (e) {
      {{probe}}
      out.{{layer "qlo"}}quota(q.limit);
      next(e);
    };
  });
}

typedef Emit = void Function(Out out);
typedef Level4 = Emit Function(String d);
typedef Level3 = Level4 Function(String c);
typedef Level2 = Level3 Function(String b);
typedef Level1 = Level2 Function(String a);

/// A maker: it takes the label and returns a closure that returns a closure, five levels down to the one that writes.
Level1 manifest(String label) {
  {{probe}}
  return (a) {
    {{probe}}
    return (b) {
      {{probe}}
      return (c) {
        {{probe}}
        return (d) {
          {{probe}}
          return (out) {
            {{probe}}
            out.{{layer "mfo"}}manifest(label + a + b + c + d);
          };
        };
      };
    };
  };
}
